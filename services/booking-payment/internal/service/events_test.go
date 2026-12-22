package service_test

import (
	"context"

	"go.uber.org/mock/gomock"
)

// txKey marks the context fakeTx gives, so inTx and notInTx can tell it.
type txKey struct{}

// fakeTx runs a "transaction" without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

// inTx matches the context of a call inside a transaction.
func inTx() gomock.Matcher {
	return gomock.Cond(func(ctx context.Context) bool { return ctx.Value(txKey{}) != nil })
}

// notInTx matches the context of a call outside of one, where Stripe must be called.
func notInTx() gomock.Matcher { return gomock.Not(inTx()) }
