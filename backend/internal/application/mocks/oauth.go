package mocks

import (
	"context"

	"github.com/google/uuid"
)

type FakeOAuthProviderRepo struct {
	FindUserByProviderFn func(ctx context.Context, provider, providerUserID string) (uuid.UUID, error)
	LinkFn               func(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error
}

func (f *FakeOAuthProviderRepo) FindUserByProvider(ctx context.Context, provider, providerUserID string) (uuid.UUID, error) {
	if f.FindUserByProviderFn != nil {
		return f.FindUserByProviderFn(ctx, provider, providerUserID)
	}
	return uuid.Nil, nil
}

func (f *FakeOAuthProviderRepo) Link(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error {
	if f.LinkFn != nil {
		return f.LinkFn(ctx, userID, provider, providerUserID)
	}
	return nil
}
