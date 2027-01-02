// Package pool makes the thumbnails of Tidewater Photos.
package pool

import (
	"context"
	"sync"
)

// Job is one upload that needs a thumbnail.
type Job struct{ ID int }

// Process starts one goroutine for each job, and holds them to workers with a
// channel of slots.
func Process(ctx context.Context, workers int, jobs <-chan Job, handle func(context.Context, Job) error) error {
	calls, cancel := context.WithCancel(ctx)
	defer cancel()

	slots := make(chan struct{}, workers)
	failures := make(chan error, 1)
	var wg sync.WaitGroup
	for calls.Err() == nil {
		select {
		case <-calls.Done():
			continue
		case slots <- struct{}{}:
		}
		var job Job
		open := false
		select {
		case <-calls.Done():
		case job, open = <-jobs:
		}
		if !open || calls.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			if err := handle(calls, job); err != nil && ctx.Err() == nil {
				select {
				case failures <- err:
				default: // Only the first failure is kept.
				}
				cancel()
			}
		}()
	}
	wg.Wait()
	select {
	case err := <-failures:
		return err
	default:
		return ctx.Err()
	}
}
