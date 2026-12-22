package service

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/attribute"

	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// methodPassword is the way to sign in that isn't an OAuth provider.
const methodPassword = "password"

// accountCounters counts new accounts and sign-ins, by method: "password" or the provider.
type accountCounters struct {
	registrations observability.Counter
	logins        observability.Counter
}

func newAccountCounters() accountCounters {
	return accountCounters{
		registrations: observability.NewCounter("parkly.registrations", "Number of accounts created, by sign-in method."),
		logins:        observability.NewCounter("parkly.logins", "Number of sign-ins, by method and result."),
	}
}

func (c accountCounters) registered(ctx context.Context, method string) {
	c.registrations.Add(ctx, attribute.String("method", method))
}

// signedIn counts a sign-in that ended with err. Many rejected ones at once can be someone
// guessing passwords.
func (c accountCounters) signedIn(ctx context.Context, method string, err error) {
	result := "ok"

	switch {
	case errors.Is(err, errs.ErrorInternal):
		result = "error"
	case err != nil:
		result = "rejected"
	}

	c.logins.Add(ctx, attribute.String("method", method), attribute.String("result", result))
}
