//go:build unix

package closer_test

import (
	"context"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/estmaxime/parkly/pkg/closer"
)

func TestNewCloser_OSSignalTriggersShutdown(t *testing.T) {
	t.Parallel()

	// The closer subscribes to SIGUSR1 from a goroutine, so a signal sent before that
	// would hit the default action and kill the test binary. A second subscriber keeps
	// SIGUSR1 caught, which makes it safe to resend until the closer reacts. It is never
	// unsubscribed, so a late duplicate can't fall through to the default action either.
	guard := make(chan os.Signal, 1)
	signal.Notify(guard, syscall.SIGUSR1)

	var closed atomic.Bool

	c := closer.NewCloser(time.Minute, syscall.SIGUSR1)
	c.Add(closer.NewCloseFn("resource", func(context.Context) error {
		closed.Store(true)

		return nil
	}))

	done := make(chan struct{})

	go func() {
		c.Wait()
		close(done)
	}()

	deadline := time.After(testTimeout)

	for {
		if err := syscall.Kill(os.Getpid(), syscall.SIGUSR1); err != nil {
			t.Fatalf("send SIGUSR1: %v", err)
		}

		select {
		case <-done:
			if !closed.Load() {
				t.Error("shutdown finished without running the close function")
			}

			return
		case <-time.After(10 * time.Millisecond):
		case <-deadline:
			t.Fatal("closer did not shut down after SIGUSR1")
		}
	}
}
