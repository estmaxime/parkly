// Package errs holds the sentinels the repositories return.
package errs

import "github.com/estmaxime/parkly/services/shared/storage/postgres"

// ErrInvalidInput means the index refuses the values, such as a listing without any rate.
var ErrInvalidInput = postgres.ErrInvalidInput
