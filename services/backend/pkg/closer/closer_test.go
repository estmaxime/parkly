package closer_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/estmaxime/parkly/pkg/closer"
)

const testTimeout = 5 * time.Second

var errClose = errors.New("close failed")

func TestMain(m *testing.M) {
	// The closer logs through the default slog logger; keep test output clean.
	slog.SetDefault(slog.New(slog.DiscardHandler))

	os.Exit(m.Run())
}

// recorder collects the names of close functions in the order they ran.
type recorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *recorder) fn(name string, err error) func(context.Context) error {
	return func(context.Context) error {
		r.mu.Lock()
		defer r.mu.Unlock()

		r.calls = append(r.calls, name)

		return err
	}
}

func (r *recorder) got() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Clone(r.calls)
}

// logRecord holds the fields of a closer log line that the tests check.
type logRecord struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Name  string `json:"name"`
	Error string `json:"error"`
	Count int    `json:"count"`
}

func decodeLogs(t *testing.T, r io.Reader) []logRecord {
	t.Helper()

	var records []logRecord

	dec := json.NewDecoder(r)
	for dec.More() {
		var rec logRecord
		if err := dec.Decode(&rec); err != nil {
			t.Fatalf("decode log line: %v", err)
		}

		records = append(records, rec)
	}

	return records
}

// waitOrFail blocks on c.Wait and fails the test if shutdown doesn't finish within testTimeout.
func waitOrFail(t *testing.T, c *closer.Closer) {
	t.Helper()

	returned := make(chan struct{})

	go func() {
		c.Wait()
		close(returned)
	}()

	select {
	case <-returned:
	case <-time.After(testTimeout):
		t.Fatal("Wait did not return: shutdown never completed")
	}
}

func TestCloseAll_RunsFunctionsInReverseOrder(t *testing.T) {
	t.Parallel()

	var r recorder

	c := closer.NewCloser(time.Second)
	c.Add(closer.NewCloseFn("logger", r.fn("logger", nil)))
	c.Add(
		closer.NewCloseFn("db", r.fn("db", nil)),
		closer.NewCloseFn("cache", r.fn("cache", nil)),
	)
	c.Add(closer.NewCloseFn("http", r.fn("http", nil)))

	c.CloseAll(t.Context())

	want := []string{"http", "cache", "db", "logger"}
	if got := r.got(); !slices.Equal(got, want) {
		t.Errorf("close order = %v, want %v", got, want)
	}
}

func TestCloseAll_ContinuesAfterFunctionError(t *testing.T) {
	t.Parallel()

	var r recorder

	c := closer.NewCloser(time.Second)
	c.Add(
		closer.NewCloseFn("db", r.fn("db", nil)),
		closer.NewCloseFn("cache", r.fn("cache", errClose)),
		closer.NewCloseFn("http", r.fn("http", nil)),
	)

	c.CloseAll(t.Context())

	want := []string{"http", "cache", "db"}
	if got := r.got(); !slices.Equal(got, want) {
		t.Errorf("closed = %v, want %v: a failing function must not stop the rest", got, want)
	}
}

func TestCloseAll_PassesContextToFunctions(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	ctx := context.WithValue(t.Context(), ctxKey{}, "shutdown")

	var got any

	c := closer.NewCloser(time.Second)
	c.Add(closer.NewCloseFn("resource", func(fnCtx context.Context) error {
		got = fnCtx.Value(ctxKey{})

		return nil
	}))

	c.CloseAll(ctx)

	if got != "shutdown" {
		t.Errorf("close function saw context value %v, want %q", got, "shutdown")
	}
}

func TestCloseAll_WithNoFunctionsCompletesShutdown(t *testing.T) {
	t.Parallel()

	c := closer.NewCloser(time.Second)
	c.CloseAll(t.Context())

	waitOrFail(t, c)
}

func TestCloseAll_RunsFunctionsOnlyOnce(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	c := closer.NewCloser(time.Second)
	c.Add(closer.NewCloseFn("resource", func(context.Context) error {
		calls.Add(1)

		return nil
	}))

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() { c.CloseAll(t.Context()) })
	}

	wg.Wait()
	c.CloseAll(t.Context())

	if n := calls.Load(); n != 1 {
		t.Errorf("close function ran %d times, want 1", n)
	}
}

//nolint:paralleltest // swaps the process-wide default slog logger
func TestCloseAll_LogsOutcomeOfEachFunction(t *testing.T) {
	var buf bytes.Buffer

	prev := slog.Default()

	t.Cleanup(func() { slog.SetDefault(prev) })

	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))

	c := closer.NewCloser(time.Second)
	c.Add(
		closer.NewCloseFn("db", func(context.Context) error { return errClose }),
		closer.NewCloseFn("cache", func(context.Context) error { return nil }),
	)

	c.CloseAll(t.Context())

	got := decodeLogs(t, &buf)
	want := []logRecord{
		{Level: "INFO", Msg: "starting graceful shutdown", Count: 2},
		{Level: "INFO", Msg: "closing resource", Name: "cache"},
		{Level: "INFO", Msg: "resource closed", Name: "cache"},
		{Level: "INFO", Msg: "closing resource", Name: "db"},
		{Level: "ERROR", Msg: "error closing resource", Name: "db", Error: errClose.Error()},
		{Level: "INFO", Msg: "All resources closed"},
	}

	if !slices.Equal(got, want) {
		t.Errorf("logs =\n%+v\nwant\n%+v", got, want)
	}
}

func TestAdd_IsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	const n = 50

	var calls atomic.Int32

	c := closer.NewCloser(time.Second)

	var wg sync.WaitGroup

	for i := range n {
		wg.Go(func() {
			c.Add(closer.NewCloseFn("resource-"+strconv.Itoa(i), func(context.Context) error {
				calls.Add(1)

				return nil
			}))
		})
	}

	wg.Wait()
	c.CloseAll(t.Context())

	if got := calls.Load(); got != n {
		t.Errorf("%d close functions ran, want %d", got, n)
	}
}

func TestWait_BlocksUntilCloseAllFinishes(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})

	c := closer.NewCloser(time.Second)
	c.Add(closer.NewCloseFn("slow", func(context.Context) error {
		close(started)
		<-release

		return nil
	}))

	returned := make(chan struct{})

	go func() {
		c.Wait()
		close(returned)
	}()

	go c.CloseAll(t.Context())

	<-started

	select {
	case <-returned:
		t.Fatal("Wait returned while a close function was still running")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)

	select {
	case <-returned:
	case <-time.After(testTimeout):
		t.Fatal("Wait did not return after shutdown finished")
	}
}

func TestSignal_RunsShutdownWithCloseDurationDeadline(t *testing.T) {
	t.Parallel()

	const closeDuration = time.Minute

	var (
		deadline    time.Time
		hasDeadline bool
	)

	c := closer.NewCloser(closeDuration, os.Interrupt)
	c.Add(closer.NewCloseFn("resource", func(ctx context.Context) error {
		deadline, hasDeadline = ctx.Deadline()

		return nil
	}))

	earliest := time.Now().Add(closeDuration)

	c.Signal()
	waitOrFail(t, c)

	latest := time.Now().Add(closeDuration)

	if !hasDeadline {
		t.Fatal("close function got a context without a deadline")
	}

	if deadline.Before(earliest) || deadline.After(latest) {
		t.Errorf("close deadline = %v, want between %v and %v", deadline, earliest, latest)
	}
}

func TestSignal_CloseDurationCancelsStuckFunctions(t *testing.T) {
	t.Parallel()

	var gotErr error

	c := closer.NewCloser(50*time.Millisecond, os.Interrupt)
	c.Add(closer.NewCloseFn("stuck", func(ctx context.Context) error {
		<-ctx.Done()

		gotErr = ctx.Err()

		return gotErr
	}))

	c.Signal()
	waitOrFail(t, c)

	if !errors.Is(gotErr, context.DeadlineExceeded) {
		t.Errorf("stuck close function got %v, want %v", gotErr, context.DeadlineExceeded)
	}
}
