// Package errs holds the sentinels the repositories return; the service layer
// translates them with errs.MapRepoError.
package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

var (
	// ErrUserNotFound is a user that doesn't exist or was deleted.
	ErrUserNotFound = errors.New("user not found")
	// ErrEmailAlreadyExists is an email another account already uses.
	ErrEmailAlreadyExists = errors.New("email already exists")
	// ErrSessionNotFound is a refresh token that is unknown, expired, revoked
	// or was issued to another device.
	ErrSessionNotFound = errors.New("session not found")
	// ErrOAuthLinkNotFound is a provider account linked to no user.
	ErrOAuthLinkNotFound = errors.New("no user linked to the oauth provider account")
	// ErrCacheMiss is a key the cache doesn't hold.
	ErrCacheMiss = errors.New("not in the cache")

	// ErrConstraintViolation is a unique or exclusion constraint the write broke (from postgres.TranslatePostgresErr).
	ErrConstraintViolation = postgres.ErrConstraintViolation
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist (from postgres.TranslatePostgresErr).
	ErrForeignKeyMissing = postgres.ErrForeignKeyMissing
	// ErrInvalidInput is a check or not-null constraint the write broke (from postgres.TranslatePostgresErr).
	ErrInvalidInput = postgres.ErrInvalidInput
)
