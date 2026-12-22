// Package postgres opens a service's database pool and applies its migrations on startup.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/Masterminds/squirrel"
	"github.com/exaring/otelpgx"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/estmaxime/parkly/services/shared/observability"
)

// PoolIface is the subset of *pgxpool.Pool used by DB and its callers.
// Swap in pgxmock.NewPool() during tests.
type PostgresPool interface {
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Ping(ctx context.Context) error
	Close()
	Reset()
	Stat() *pgxpool.Stat
}

// IsoLevel is the isolation level of a transaction run by InTx.
type IsoLevel uint8

// Postgres runs read uncommitted as read committed, so it has no level of its own here.
const (
	ReadCommitted IsoLevel = iota
	RepeatableRead
	Serializable
)

// toPgx returns pgx's name for the level.
func (l IsoLevel) toPgx() pgx.TxIsoLevel {
	switch l {
	case RepeatableRead:
		return pgx.RepeatableRead
	case Serializable:
		return pgx.Serializable
	case ReadCommitted:
	}

	return pgx.ReadCommitted
}

// TxOptions returns the options InTx begins a transaction of this level with.
func (l IsoLevel) TxOptions() pgx.TxOptions {
	return pgx.TxOptions{IsoLevel: l.toPgx()} //nolint:exhaustruct // defaults for the rest
}

// DB is a service's connection pool plus a squirrel builder for Postgres placeholders.
type DB struct {
	Pool    PostgresPool
	Builder squirrel.StatementBuilderType
}

// New opens the pool, traces and measures what goes through it, and applies the migrations in
// cfg.MigPath.
func New(ctx context.Context, cfg Config) (*DB, error) {
	connString := (&url.URL{ //nolint:exhaustruct // only the parts a DSN needs
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Username, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.Database,
		RawQuery: "sslmode=disable",
	}).String()

	postgresCfg, err := pgxpool.ParseConfig(
		fmt.Sprintf("%s&pool_max_conns=%d&pool_min_conns=%d", connString, cfg.MaxConns, cfg.MinConns))
	if err != nil {
		return nil, fmt.Errorf("unable to parse database connection config: %w", err)
	}

	postgresCfg.ConnConfig.Tracer = newTracer()

	pool, err := pgxpool.NewWithConfig(ctx, postgresCfg)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := otelpgx.RecordStats(pool); err != nil {
		pool.Close()

		return nil, fmt.Errorf("measure the connection pool: %w", err)
	}

	db := &DB{
		Pool:    pool,
		Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}

	if err := doMigrate(connString, cfg.MigPath); err != nil {
		pool.Close()

		return nil, err
	}

	return db, nil
}

// newTracer gives every statement a span, inside a trace that is recorded, and measures it.
// Spans have the statement without its arguments, which can be anyone's data.
func newTracer() *otelpgx.Tracer {
	return otelpgx.NewTracer(
		otelpgx.WithSpanNameFunc(observability.SQLSummary),
		otelpgx.WithMetricOperationName(func(_ context.Context, statement string) string {
			return observability.SQLSummary(statement)
		}),
		// One for every statement, and the pool's metrics have the waiting time.
		otelpgx.WithDisableAcquireTracer(),
	)
}

func doMigrate(connStr, migPath string) error {
	m, err := migrate.New("file://"+migPath, connStr)
	if err != nil {
		return fmt.Errorf("failed creating migrations: %w", err)
	}

	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed executing migrations: %w", err)
	}

	return nil
}

// querier is what a pool and a transaction have in common.
type querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Exec runs a statement that returns no rows. Inside WithinTx it runs in that transaction.
func (db *DB) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return db.querier(ctx).Exec(ctx, query, args...)
}

// Query runs a query that returns rows. Inside WithinTx it runs in that transaction.
func (db *DB) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) { //nolint:ireturn // pgx's own interface
	return db.querier(ctx).Query(ctx, query, args...)
}

// QueryRow runs a query that returns at most one row. Inside WithinTx it runs in that transaction.
func (db *DB) QueryRow(ctx context.Context, query string, args ...any) pgx.Row { //nolint:ireturn // pgx's own interface
	return db.querier(ctx).QueryRow(ctx, query, args...)
}

// Close closes every connection of the pool.
func (db *DB) Close() {
	db.Pool.Close()
}

// Ping checks that the database answers.
func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

// Reset closes the pool's idle connections and marks the busy ones to close when released.
func (db *DB) Reset() {
	db.Pool.Reset()
}

// Stat returns the pool's statistics.
func (db *DB) Stat() *pgxpool.Stat {
	return db.Pool.Stat()
}

// errNestedIsoLevel is returned by an InTx inside WithinTx that asks for more than read committed.
var errNestedIsoLevel = errors.New("a transaction inside WithinTx can only be read committed")

// InTx runs fn in a transaction at the given isolation level and commits it unless fn fails.
// An error from fn is returned unchanged.
//
// Inside WithinTx it joins that transaction: fn runs in it, and WithinTx commits or rolls back.
// It is not a savepoint, so what fn did before it failed is only undone with the whole transaction.
func (db *DB) InTx(ctx context.Context, level IsoLevel, fn func(tx pgx.Tx) error) error {
	if tx, ok := db.txFrom(ctx); ok {
		if level != ReadCommitted {
			return errNestedIsoLevel
		}

		return fn(tx)
	}

	tx, err := db.Pool.BeginTx(ctx, level.TxOptions())
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// WithinTx runs fn in one read committed transaction and commits it unless fn fails. Everything
// that uses db with the context fn gets runs in that transaction, so a service can make several
// repositories, and the outbox, write together. An error from fn is returned unchanged.
//
// fn must return every error it gets: a call that failed may have written half of its changes,
// and only the rollback undoes them. A WithinTx or InTx inside it joins the transaction.
//
// Keep calls to other services, Stripe and Redis out of fn. They would hold the transaction's row
// locks while they wait, and they aren't undone when it rolls back. fn must not use its context
// in another goroutine either: a transaction runs one statement at a time.
func (db *DB) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return db.InTx(ctx, ReadCommitted, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{db: db}, tx))
	})
}

// HasTx reports whether ctx carries a transaction that WithinTx of db started.
func (db *DB) HasTx(ctx context.Context) bool {
	_, ok := db.txFrom(ctx)

	return ok
}

// txKey is the context key of the transaction WithinTx runs on db.
type txKey struct{ db *DB }

// txFrom returns the transaction in ctx, if WithinTx of db started one.
func (db *DB) txFrom(ctx context.Context) (pgx.Tx, bool) { //nolint:ireturn // pgx's own interface
	tx, ok := ctx.Value(txKey{db: db}).(pgx.Tx)

	return tx, ok
}

// querier returns the transaction in ctx, or the pool.
func (db *DB) querier(ctx context.Context) querier {
	if tx, ok := db.txFrom(ctx); ok {
		return tx
	}

	return db.Pool
}
