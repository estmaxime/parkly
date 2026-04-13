package mocks

import (
	"context"

	"google.golang.org/api/idtoken"
)

type FakeGoogleIDTokenValidator struct {
	ValidateFn func(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error)
}

func (f *FakeGoogleIDTokenValidator) Validate(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error) {
	if f.ValidateFn != nil {
		return f.ValidateFn(ctx, idToken, audience)
	}
	return nil, nil
}
