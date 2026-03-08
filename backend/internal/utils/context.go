package utils

import (
	"context"
	"fmt"
)

func StopWithContext(ctx context.Context, stopFunc func() error) error {
	errCh := make(chan error)
	go func() {
		errCh <- stopFunc()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("shutdown of service timed out: %w", ctx.Err())
	case err := <-errCh:
		return fmt.Errorf("failed to shutdown service: %w", err)
	}
}
