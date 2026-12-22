package api

import (
	"fmt"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// callError turns a failed call to another service into this service's error.
// When that service couldn't answer in time it is ErrorDependencyUnavailable, with
// msg shown to the client; anything else is a bug or a wrong setup, so internal.
func callError(msg, call string, err error) error {
	err = fmt.Errorf("%s: %w", call, err)

	if sharedgrpc.Unavailable(err) {
		return errs.ErrDependencyUnavailable(msg, err)
	}

	return errs.ErrInternal("an unexpected error occurred while processing the request", err)
}
