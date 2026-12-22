package closer

import (
	"context"
	"slices"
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

// Closing stops a job and waits for it before closing what the job uses.
func TestCloser_RunJob(t *testing.T) {
	t.Parallel()

	c := NewCloser(zap.NewNop(), time.Second)

	var closed []string

	c.Add(NewCloseFn("database", func(context.Context) error {
		closed = append(closed, "database")

		return nil
	}))

	started := make(chan struct{})

	c.RunJob("job", func(ctx context.Context) {
		close(started)
		<-ctx.Done()

		closed = append(closed, "job")
	})

	<-started
	c.CloseAll(t.Context())

	if want := []string{"job", "database"}; !slices.Equal(closed, want) {
		t.Errorf("closed %v, want %v", closed, want)
	}
}
