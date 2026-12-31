package ui

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
)

// job is one long action: a start, a check, a stop or a reset. One runs at a
// time, and the last one stays so that the page can show how it ended.
type job struct {
	ID   int
	Kind string
	Lab  string

	mu      sync.Mutex
	out     bytes.Buffer
	running bool
	failure string
	problem *problem
}

// The end of the output is what says what went wrong.
const keptOutput = 200 << 10

func (j *job) Write(b []byte) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.out.Write(b)
	if extra := j.out.Len() - keptOutput; extra > 0 {
		j.out.Next(extra)
	}
	return len(b), nil
}

type jobView struct {
	ID      int      `json:"id"`
	Kind    string   `json:"kind"`
	Lab     string   `json:"lab"`
	Running bool     `json:"running"`
	Output  string   `json:"output"`
	Error   string   `json:"error,omitempty"`
	Problem *problem `json:"problem,omitempty"`
}

func (j *job) view() *jobView {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return &jobView{j.ID, j.Kind, j.Lab, j.running, strings.ToValidUTF8(j.out.String(), "?"), j.failure, j.problem}
}

func (j *job) finish(err error, memory int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.running = false
	if err != nil {
		j.failure = err.Error()
	}
	j.problem = classify(j.failure+"\n"+j.out.String(), memory, err != nil)
}

type jobs struct {
	mu      sync.Mutex
	current *job
	next    int
	wait    sync.WaitGroup
}

func (all *jobs) last() *job {
	all.mu.Lock()
	defer all.mu.Unlock()
	return all.current
}

func (all *jobs) busy() (string, bool) {
	j := all.last()
	if j == nil {
		return "", false
	}
	v := j.view()
	return v.Kind, v.Running
}

// start runs work in the background, unless something is running already.
func (all *jobs) start(ctx context.Context, kind, lab string, memory int, work func(context.Context, *job) error) (*job, error) {
	all.mu.Lock()
	defer all.mu.Unlock()
	if all.current != nil {
		if v := all.current.view(); v.Running {
			return nil, fmt.Errorf("wait until the %s has finished", v.Kind)
		}
	}
	all.next++
	j := &job{ID: all.next, Kind: kind, Lab: lab, running: true}
	all.current = j
	all.wait.Add(1)
	go func() {
		defer all.wait.Done()
		j.finish(work(ctx, j), memory)
	}()
	return j, nil
}
