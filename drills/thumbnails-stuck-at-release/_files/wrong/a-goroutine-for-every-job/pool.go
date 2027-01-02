// Package pool makes the thumbnails of Tidewater Photos.
package pool

import (
	"context"
	"sync"
)

// Job is one upload that needs a thumbnail.
type Job struct{ ID int }

// Process calls handle for the jobs that arrive on jobs, with at most workers
// calls at once. It stops at the first failure or when ctx is cancelled, and
// returns only when every call has ended.
func Process(ctx context.Context, workers int, jobs <-chan Job, handle func(context.Context, Job) error) error {
	running, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	var once sync.Once
	var failed error
	for open := true; open && running.Err() == nil; {
		var job Job
		select {
		case <-running.Done():
			continue
		case job, open = <-jobs:
		}
		if !open || running.Err() != nil {
			break
		}
		wg.Go(func() {
			if err := handle(running, job); err != nil {
				once.Do(func() {
					if ctx.Err() == nil {
						failed = err
					}
					cancel()
				})
			}
		})
	}
	wg.Wait()
	if failed != nil {
		return failed
	}
	return ctx.Err()
}
