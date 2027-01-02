// Example tests, and the helpers the other tests use too.
package pool

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
)

var errBroken = errors.New("the upload is not a picture")

// fail reports how the program behaved.
func fail(t *testing.T, input, expected, got string) {
	t.Helper()
	t.Fatalf("input: %s\nexpected: %s\ngot: %s", input, expected, got)
}

// queue holds jobs 1 to n. An open queue has more to come.
func queue(n int, open bool) chan Job {
	jobs := make(chan Job, n)
	for i := 1; i <= n; i++ {
		jobs <- Job{ID: i}
	}
	if !open {
		close(jobs)
	}
	return jobs
}

// start runs Process and returns where its result arrives.
func start(ctx context.Context, workers int, jobs <-chan Job, handle func(context.Context, Job) error) <-chan error {
	done := make(chan error, 1)
	go func() { done <- Process(ctx, workers, jobs, handle) }()
	return done
}

// result waits until nothing more can happen and gives what Process returned.
func result(t *testing.T, input string, done <-chan error) error {
	t.Helper()
	synctest.Wait()
	select {
	case err := <-done:
		return err
	default:
		fail(t, input, "Process has returned", "Process is still waiting")
		return nil
	}
}

func say(err error) string {
	if err == nil {
		return "nil"
	}
	return fmt.Sprintf("the error %q", err)
}

func TestHandlesEveryJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		handled := map[int]int{}
		input := "3 workers and 20 jobs, then the channel is closed"
		err := result(t, input, start(t.Context(), 3, queue(20, false), func(_ context.Context, j Job) error {
			mu.Lock()
			defer mu.Unlock()
			handled[j.ID]++
			return nil
		}))
		if err != nil {
			fail(t, input, "nil", say(err))
		}
		for id := 1; id <= 20; id++ {
			if handled[id] != 1 {
				fail(t, input, "every job handled once", fmt.Sprintf("job %d handled %d times", id, handled[id]))
			}
		}
	})
}

func TestReturnsTheErrorOfACall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		input := "1 worker, and the third of 5 jobs fails"
		err := result(t, input, start(t.Context(), 1, queue(5, false), func(_ context.Context, j Job) error {
			if j.ID == 3 {
				return errBroken
			}
			return nil
		}))
		if !errors.Is(err, errBroken) {
			fail(t, input, say(errBroken), say(err))
		}
	})
}
