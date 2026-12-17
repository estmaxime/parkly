package closer

import (
	"context"
	"syscall"
	"testing"
	"time"

	"go.uber.org/zap"
)

const (
	defaultTimeout = time.Second
)

func Test_CloserAdd(t *testing.T) {
	testCases := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "test", timeout: defaultTimeout},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCloser(zap.NewNop(), tc.timeout, syscall.SIGINT, syscall.SIGTERM)

			dependency := struct {
				closed bool
			}{
				closed: false,
			}

			c.Add(NewCloseFn(tc.name, func(ctx context.Context) error {
				dependency.closed = true
				return nil
			}))

			// check outcome of the func, if it was really closed
		})
	}
}

func Test_CloserCloseAll(t *testing.T) {

}

func Test_CloseFlow(t *testing.T) {

}
