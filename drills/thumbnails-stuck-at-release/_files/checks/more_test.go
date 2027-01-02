// Cases that run only in a check.
package pool

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

// held is a handle whose calls stay in progress until they are let go.
type held struct {
	started, running atomic.Int32
	release          chan struct{}
}

func hold() *held { return &held{release: make(chan struct{})} }

func (h *held) handle(context.Context, Job) error {
	h.started.Add(1)
	h.running.Add(1)
	defer h.running.Add(-1)
	<-h.release
	return nil
}

func calls(n int32) string {
	if n == 1 {
		return "1 call"
	}
	return fmt.Sprintf("%d calls", n)
}

func TestRunsAsManyCallsAsWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := hold()
		input := "3 workers, 10 jobs and calls that take a while"
		done := start(t.Context(), 3, queue(10, false), h.handle)
		synctest.Wait()
		running := h.running.Load()
		close(h.release)
		if running != 3 {
			fail(t, input, "3 calls in progress", calls(running)+" in progress")
		}
		if err := result(t, input, done); err != nil {
			fail(t, input, "nil", say(err))
		}
		if n := h.started.Load(); n != 10 {
			fail(t, input, "10 calls in all", calls(n))
		}
	})
}

// failOne makes the call that starts last among workers fail, once every worker
// is busy. The others wait for release.
func failOne(workers int32, h *held) func(context.Context, Job) error {
	all := make(chan struct{})
	return func(context.Context, Job) error {
		if n := h.started.Add(1); n == workers {
			close(all)
			return errBroken
		} else if n < workers {
			<-all
		}
		<-h.release
		return nil
	}
}

func TestStartsNoCallAfterAnError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := hold()
		input := "32 workers and 1000 jobs: one call fails, then the other 31 end well"
		done := start(t.Context(), 32, queue(1000, false), failOne(32, h))
		synctest.Wait()
		before := h.started.Load()
		close(h.release)
		err := result(t, input, done)
		if n := h.started.Load(); before != 32 || n != 32 {
			fail(t, input, "32 calls in all", calls(n))
		}
		if !errors.Is(err, errBroken) {
			fail(t, input, say(errBroken), say(err))
		}
	})
}

func TestAnErrorCancelsTheOtherCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var started, cancelled atomic.Int32
		all := make(chan struct{})
		release := make(chan struct{})
		defer close(release)
		input := "3 workers: one call fails while two others work until their context is cancelled"
		done := start(t.Context(), 3, queue(3, false), func(ctx context.Context, _ Job) error {
			switch started.Add(1) {
			case 3:
				close(all)
				return errBroken
			default:
				<-all
			}
			select {
			case <-ctx.Done():
				cancelled.Add(1)
				return ctx.Err()
			case <-release:
				return nil
			}
		})
		synctest.Wait()
		if n := cancelled.Load(); n != 2 {
			fail(t, input, "2 calls see their context cancelled", calls(n)+" saw it")
		}
		if err := result(t, input, done); !errors.Is(err, errBroken) {
			fail(t, input, say(errBroken), say(err))
		}
	})
}

func TestCancellingStopsAnIdlePool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := queue(0, true)
		defer close(jobs)
		ctx, cancel := context.WithCancel(t.Context())
		input := "3 workers, an open channel with no jobs, and then ctx is cancelled"
		done := start(ctx, 3, jobs, hold().handle)
		synctest.Wait()
		cancel()
		if err := result(t, input, done); !errors.Is(err, context.Canceled) {
			fail(t, input, say(context.Canceled), say(err))
		}
	})
}

func TestStartsNoCallAfterCancelling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := hold()
		ctx, cancel := context.WithCancel(t.Context())
		input := "32 workers, 1000 jobs: ctx is cancelled while 32 calls run, and they then fail"
		done := start(ctx, 32, queue(1000, false), func(ctx context.Context, j Job) error {
			_ = h.handle(ctx, j)
			return errors.New("the upload was interrupted")
		})
		synctest.Wait()
		cancel()
		synctest.Wait()
		close(h.release)
		err := result(t, input, done)
		if n := h.started.Load(); n != 32 {
			fail(t, input, "32 calls in all", calls(n))
		}
		if !errors.Is(err, context.Canceled) {
			fail(t, input, say(context.Canceled), say(err))
		}
	})
}

func TestWaitsForTheCallsInProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := hold()
		ctx, cancel := context.WithCancel(t.Context())
		input := "3 calls that do not end at once, and then ctx is cancelled"
		done := start(ctx, 3, queue(3, false), h.handle)
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case <-done:
			n := h.running.Load()
			close(h.release)
			fail(t, input, "Process returns after the calls have ended", "it returned with "+calls(n)+" still running")
		default:
		}
		close(h.release)
		result(t, input, done)
	})
}

func TestSeveralCallsFailAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		input := "8 workers whose calls all fail at the same moment"
		done := start(t.Context(), 8, queue(8, false), func(context.Context, Job) error {
			<-release
			return errBroken
		})
		synctest.Wait()
		close(release)
		if err := result(t, input, done); !errors.Is(err, errBroken) {
			fail(t, input, say(errBroken), say(err))
		}
	})
}

func TestLeavesNoGoroutineBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		before := runtime.NumGoroutine()
		ok := func(context.Context, Job) error { return nil }
		broken := func(context.Context, Job) error { return errBroken }

		result(t, "jobs that all work", start(t.Context(), 4, queue(20, false), ok))
		result(t, "jobs that all fail", start(t.Context(), 4, queue(20, false), broken))
		jobs := queue(0, true)
		defer close(jobs)
		ctx, cancel := context.WithCancel(t.Context())
		done := start(ctx, 4, jobs, ok)
		synctest.Wait()
		cancel()
		result(t, "a pool that is cancelled", done)

		synctest.Wait()
		if left := runtime.NumGoroutine() - before; left > 0 {
			fail(t, "a run that works, one that fails and one that is cancelled", "no goroutine left", fmt.Sprintf("%d still there", left))
		}
	})
}
