package closer

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"time"
)

// TODO: use single logger, not slog and zap combined

type closeFn struct {
	name string
	fn   func(context.Context) error
}

type Closer struct {
	mu       sync.Mutex
	once     sync.Once
	done     chan struct{}
	shutdown chan os.Signal
	funcs    []closeFn
}

func NewCloseFn(name string, fn func(context.Context) error) closeFn {
	return closeFn{
		name: name,
		fn:   fn,
	}
}

func NewCloser(closeDuration time.Duration, sigs ...os.Signal) *Closer {
	c := &Closer{
		done:     make(chan struct{}),
		shutdown: make(chan os.Signal, 1),
	}

	if len(sigs) > 0 {
		go func() {
			signal.Notify(c.shutdown, sigs...)
			<-c.shutdown
			signal.Stop(c.shutdown)
			ctx, cancel := context.WithTimeout(context.Background(), closeDuration)
			c.CloseAll(ctx)
			cancel()
		}()
	}

	return c
}

func (c *Closer) Add(f ...closeFn) {
	for _, fn := range f {
		c.add(fn)
	}
}

func (c *Closer) Signal() {
	close(c.shutdown)
}

func (c *Closer) Wait() {
	<-c.done
}

func (c *Closer) CloseAll(ctx context.Context) {
	c.closeAll(ctx)
}

func (c *Closer) add(fn closeFn) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.funcs = append(c.funcs, fn)
}

func (c *Closer) closeAll(ctx context.Context) {
	c.once.Do(func() {
		defer close(c.done)

		c.mu.Lock()
		funcs := c.funcs
		c.funcs = nil
		c.mu.Unlock()

		if len(funcs) == 0 {
			return
		}

		slog.Info("starting graceful shutdown", "count", len(funcs))

		for i := len(funcs) - 1; i >= 0; i-- {
			f := funcs[i]

			start := time.Now()
			slog.Info("closing resource", "name", f.name)

			if err := f.fn(ctx); err != nil {
				slog.Error("error closing resource",
					"name", f.name,
					"error", err,
					"duration", time.Since(start),
				)
			} else {
				slog.Info("resource closed", "name", f.name, "duration", time.Since(start))
			}
		}

		slog.Info("All resources closed")
	})
}
