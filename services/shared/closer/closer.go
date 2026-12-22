package closer

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"go.uber.org/zap"
)

type closeFn struct {
	name string
	fn   func(context.Context) error
}

type Closer struct {
	logger   *zap.Logger
	mu       sync.Mutex
	once     sync.Once
	stopOnce sync.Once
	done     chan struct{}
	stop     chan struct{}
	funcs    []closeFn
}

func NewCloseFn(name string, fn func(context.Context) error) closeFn {
	return closeFn{
		name: name,
		fn:   fn,
	}
}

func NewCloser(l *zap.Logger, timeout time.Duration, sigs ...os.Signal) *Closer {
	c := &Closer{logger: l, done: make(chan struct{}), stop: make(chan struct{})}
	sigCh := make(chan os.Signal, 1)
	if len(sigs) > 0 {
		signal.Notify(sigCh, sigs...)
	}
	go func() {
		select {
		case <-sigCh:
		case <-c.stop:
		}
		signal.Stop(sigCh) // a second Ctrl+C now force-kills the process
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		c.CloseAll(ctx)
	}()
	return c
}

func (c *Closer) Signal() {
	c.stopOnce.Do(func() {
		close(c.stop)
		c.logger.Debug("Signaled", zap.Time("timestamp", time.Now()))
	})
}

func (c *Closer) Add(f ...closeFn) {
	for _, fn := range f {
		c.add(fn)
		c.logger.Debug("Added", zap.String("name", fn.name))
	}
}

// RunJob starts run in the background, such as a service's outbox relay or Kafka consumer.
// Closing cancels its context and waits for it to return, before it closes what was added
// earlier: add the connections a job uses before the job.
func (c *Closer) RunJob(name string, run func(ctx context.Context)) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)

		run(ctx)
	}()

	c.Add(NewCloseFn(name, func(closeCtx context.Context) error {
		cancel()

		select {
		case <-done:
			return nil
		case <-closeCtx.Done():
			return fmt.Errorf("wait for the %s to stop: %w", name, closeCtx.Err())
		}
	}))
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

		c.logger.Info("starting graceful shutdown", zap.Int("count", len(funcs)))

		for i := len(funcs) - 1; i >= 0; i-- {
			f := funcs[i]

			start := time.Now()
			c.logger.Info("closing resource", zap.String("name", f.name))

			if err := f.fn(ctx); err != nil {
				c.logger.Error("error closing resource",
					zap.String("name", f.name),
					zap.Error(err),
					zap.Duration("duration", time.Since(start)),
				)
				continue
			}

			c.logger.Info("resource closed", zap.String("name", f.name), zap.Duration("duration", time.Since(start)))
		}

		c.logger.Info("Closed all resources")
	})
}
