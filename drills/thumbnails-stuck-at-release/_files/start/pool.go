// Package pool makes the thumbnails of Tidewater Photos.
package pool

import (
	"context"
	"sync"
)

// Job is one upload that needs a thumbnail.
type Job struct{ ID int }

// Process calls handle for the jobs that arrive on jobs, with at most workers
// calls at once.
func Process(ctx context.Context, workers int, jobs <-chan Job, handle func(context.Context, Job) error) error {
	var wg sync.WaitGroup
	var failed error
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if err := handle(ctx, job); err != nil {
					failed = err
				}
			}
		}()
	}
	wg.Wait()
	return failed
}
