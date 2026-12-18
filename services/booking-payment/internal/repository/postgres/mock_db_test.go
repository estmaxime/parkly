package postgres

import (
	"testing"

	"github.com/Masterminds/squirrel"
	pgxmock "github.com/pashagolub/pgxmock/v3"

	pkgpostgres "github.com/estmaxime/parkly/pkg/storage/postgres"
)

// newMockDB and anyArgs are duplicated from the monolith's postgres/user_test.go,
// which went to user.

func newMockDB(t *testing.T) (*pkgpostgres.DB, pgxmock.PgxPoolIface) {
	t.Helper()
	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	db := &pkgpostgres.DB{
		Pool:    mock,
		Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
	return db, mock
}

// anyArgs returns n AnyArg() matchers — used when we don't want to pin exact arg values.
func anyArgs(n int) []interface{} {
	args := make([]interface{}, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}
	return args
}
