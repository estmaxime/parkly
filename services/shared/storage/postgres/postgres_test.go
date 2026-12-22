package postgres_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

// fakePool hands out tx, or fails with beginErr. Any other pool method but Exec panics.
type fakePool struct {
	postgres.PostgresPool

	tx       *fakeTx
	beginErr error
	opts     pgx.TxOptions // what BeginTx was called with
	begun    int
	executed []string
}

func (p *fakePool) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	p.executed = append(p.executed, sql)

	return pgconn.CommandTag{}, nil
}

func (p *fakePool) BeginTx(_ context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	p.opts = opts
	p.begun++

	if p.beginErr != nil {
		return nil, p.beginErr
	}

	return p.tx, nil
}

// fakeTx records what ran in the transaction and how it ended. Any method but Exec, Commit and
// Rollback panics.
type fakeTx struct {
	pgx.Tx

	commitErr  error
	committed  bool
	rolledBack bool
	executed   []string
}

func (tx *fakeTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	tx.executed = append(tx.executed, sql)

	return pgconn.CommandTag{}, nil
}

func (tx *fakeTx) Commit(context.Context) error {
	if tx.commitErr != nil {
		return tx.commitErr
	}

	tx.committed = true

	return nil
}

func (tx *fakeTx) Rollback(context.Context) error {
	if tx.committed {
		return pgx.ErrTxClosed
	}

	tx.rolledBack = true

	return nil
}

func TestDB_InTx(t *testing.T) {
	t.Parallel()

	errBegin := errors.New("no connection")
	errFn := errors.New("insert failed")
	errCommit := errors.New("connection lost")

	testCases := []struct {
		name           string
		beginErr       error
		fnErr          error
		commitErr      error
		want           error
		wantFnCalled   bool
		wantCommitted  bool
		wantRolledBack bool
	}{
		{name: "commits when fn succeeds", wantFnCalled: true, wantCommitted: true},
		{name: "rolls back when fn fails", fnErr: errFn, want: errFn, wantFnCalled: true, wantRolledBack: true},
		{name: "fails when begin fails", beginErr: errBegin, want: errBegin},
		{name: "fails when commit fails", commitErr: errCommit, want: errCommit, wantFnCalled: true, wantRolledBack: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tx := &fakeTx{commitErr: tc.commitErr}
			pool := &fakePool{tx: tx, beginErr: tc.beginErr}
			db := &postgres.DB{Pool: pool}

			fnCalled := false

			err := db.InTx(t.Context(), postgres.ReadCommitted, func(got pgx.Tx) error {
				fnCalled = true

				if got != pgx.Tx(tx) {
					t.Errorf("fn got tx %v, want the one the pool began", got)
				}

				return tc.fnErr
			})

			if !errors.Is(err, tc.want) {
				t.Fatalf("InTx() = %v, want %v", err, tc.want)
			}

			if fnCalled != tc.wantFnCalled {
				t.Errorf("fn called = %t, want %t", fnCalled, tc.wantFnCalled)
			}

			if tx.committed != tc.wantCommitted || tx.rolledBack != tc.wantRolledBack {
				t.Errorf("committed = %t, rolled back = %t, want %t, %t",
					tx.committed, tx.rolledBack, tc.wantCommitted, tc.wantRolledBack)
			}
		})
	}
}

func TestDB_InTx_IsoLevel(t *testing.T) {
	t.Parallel()

	for level, want := range map[postgres.IsoLevel]pgx.TxIsoLevel{
		postgres.ReadCommitted:  pgx.ReadCommitted,
		postgres.RepeatableRead: pgx.RepeatableRead,
		postgres.Serializable:   pgx.Serializable,
	} {
		t.Run(string(want), func(t *testing.T) {
			t.Parallel()

			pool := &fakePool{tx: &fakeTx{}}
			db := &postgres.DB{Pool: pool}

			if err := db.InTx(t.Context(), level, func(pgx.Tx) error { return nil }); err != nil {
				t.Fatalf("InTx() = %v, want nil", err)
			}

			if wantOpts := (pgx.TxOptions{IsoLevel: want}); pool.opts != wantOpts {
				t.Errorf("transaction options = %+v, want %+v", pool.opts, wantOpts)
			}
		})
	}
}

func TestDB_InTx_RollsBackOnPanic(t *testing.T) {
	t.Parallel()

	tx := &fakeTx{}
	db := &postgres.DB{Pool: &fakePool{tx: tx}}

	defer func() {
		if recover() == nil {
			t.Error("InTx swallowed the panic")
		}

		if tx.committed || !tx.rolledBack {
			t.Errorf("committed = %t, rolled back = %t, want false, true", tx.committed, tx.rolledBack)
		}
	}()

	err := db.InTx(t.Context(), postgres.ReadCommitted, func(pgx.Tx) error { panic("boom") })
	t.Errorf("InTx returned %v, want a panic", err)
}

// Everything inside WithinTx, a nested WithinTx and InTx included, runs in one transaction.
func TestDB_WithinTx(t *testing.T) {
	t.Parallel()

	errFn := errors.New("insert failed")

	for name, fnErr := range map[string]error{"commits": nil, "rolls back": errFn} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tx := &fakeTx{}
			pool := &fakePool{tx: tx}
			db := &postgres.DB{Pool: pool}

			exec := func(ctx context.Context, sql string) {
				if _, err := db.Exec(ctx, sql); err != nil {
					t.Errorf("Exec(%s) = %v", sql, err)
				}
			}

			outside := t.Context()

			err := db.WithinTx(outside, func(ctx context.Context) error {
				if !db.HasTx(ctx) {
					t.Error("HasTx is false inside WithinTx")
				}

				exec(ctx, "direct")
				exec(outside, "outside")

				if err := db.WithinTx(ctx, func(ctx context.Context) error {
					exec(ctx, "nested")

					return nil
				}); err != nil {
					t.Errorf("nested WithinTx() = %v", err)
				}

				if tx.committed {
					t.Error("the nested WithinTx committed the transaction")
				}

				return db.InTx(ctx, postgres.ReadCommitted, func(joined pgx.Tx) error {
					if joined != pgx.Tx(tx) {
						t.Errorf("InTx got %v, want the transaction of WithinTx", joined)
					}

					return fnErr
				})
			})

			if !errors.Is(err, fnErr) {
				t.Fatalf("WithinTx() = %v, want %v", err, fnErr)
			}

			if pool.begun != 1 {
				t.Errorf("began %d transactions, want 1", pool.begun)
			}

			if tx.committed != (fnErr == nil) || tx.rolledBack != (fnErr != nil) {
				t.Errorf("committed = %t, rolled back = %t after %v", tx.committed, tx.rolledBack, fnErr)
			}

			if want := []string{"direct", "nested"}; !slices.Equal(tx.executed, want) {
				t.Errorf("ran %v in the transaction, want %v", tx.executed, want)
			}

			if want := []string{"outside"}; !slices.Equal(pool.executed, want) {
				t.Errorf("ran %v outside the transaction, want %v", pool.executed, want)
			}
		})
	}
}

// Two databases don't share a transaction, and a joined one can't change its isolation level.
func TestDB_WithinTx_Limits(t *testing.T) {
	t.Parallel()

	db := &postgres.DB{Pool: &fakePool{tx: &fakeTx{}}}
	other := &postgres.DB{Pool: &fakePool{tx: &fakeTx{}}}

	err := db.WithinTx(t.Context(), func(ctx context.Context) error {
		if other.HasTx(ctx) {
			t.Error("another database sees the transaction")
		}

		if err := db.InTx(ctx, postgres.Serializable, func(pgx.Tx) error { return nil }); err == nil {
			t.Error("a serializable InTx joined a read committed transaction")
		}

		return nil
	})
	if err != nil {
		t.Errorf("WithinTx() = %v", err)
	}
}
