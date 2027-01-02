// Package pool makes the thumbnails of Tidewater Photos.
package pool

import (
	"context"
	"sync"
	"sync/atomic"
)

// Job is one upload that needs a thumbnail.
type Job struct{ ID int }

// Process calls handle for the jobs that arrive on jobs, with at most workers
// calls at once. It stops at the first failure or when ctx is cancelled, and
// returns only when every call has ended.
func Process(ctx context.Context, workers int, jobs <-chan Job, handle func(context.Context, Job) error) error {
	running, cancel := context.WithCancel(ctx)
	defer cancel()

	var stopping atomic.Bool
	var wg sync.WaitGroup
	var once sync.Once
	var failed error
	for range workers {
		wg.Go(func() {
			for {
				select {
				case <-running.Done():
					return
				case job, open := <-jobs:
					// Both may have been ready, and select picks either.
					if !open || running.Err() != nil || stopping.Load() {
						return
					}
					if err := handle(running, job); err != nil {
						once.Do(func() {
							if ctx.Err() == nil {
								failed = err
							}
							stopping.Store(true)
						})
					}
				}
			}
		})
	}
	wg.Wait()
	if failed != nil {
		return failed
	}
	return ctx.Err()
}
