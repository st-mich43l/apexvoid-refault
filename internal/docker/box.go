package docker

// A box runs a program that cannot be trusted, such as a learner's solution to a
// drill: one container with no network, no rights and nothing of the computer
// but one folder, which it can only read. It is removed whatever happens.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

// BoxLabel marks every box, so that one can be found if it is ever left behind.
const BoxLabel = "refault.drill"

// Why a box was stopped before its program ended.
const (
	StoppedByTime   = "time"
	StoppedByOutput = "output"
)

const (
	// BoxTime and BoxOutput are what a box may take before it is stopped.
	BoxTime   = 60 * time.Second
	BoxOutput = 1 << 20

	BoxMemory = "512m"
	boxTmp    = "128m"
	boxPids   = "256"
)

type Box struct {
	Image string
	Dir   string        // Mounted read-only at /work.
	Time  time.Duration // BoxTime when zero.
}

// Ran is what came of a box.
type Ran struct {
	Output  []byte // Both streams, at most BoxOutput bytes.
	Exit    int    // The program's exit status, when Stopped is empty.
	Stopped string // StoppedByTime, StoppedByOutput or empty.
}

// options are the limits of a box. The tmpfs allows running programs, because a
// compiled test is one.
func (b Box) options(name string) []string {
	cpus := "2"
	if runtime.NumCPU() < 2 {
		cpus = "1"
	}
	return []string{
		"--name", name, "--label", BoxLabel,
		"--rm", "--pull", "never", "--init", "--log-driver", "none",
		"--network", "none", "--ipc", "none",
		"--user", "65534:65534", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only", "--tmpfs", "/tmp:rw,exec,nosuid,nodev,mode=1777,size=" + boxTmp,
		// Docker mounts a writable folder for message queues. This covers it.
		"--tmpfs", "/dev/mqueue:ro,noexec,nosuid,nodev,mode=0555,size=4k",
		"--memory", BoxMemory, "--memory-swap", BoxMemory, "--cpus", cpus, "--pids-limit", boxPids,
		"--ulimit", "core=0",
		"--mount", "type=bind,source=" + b.Dir + ",target=/work,readonly",
		"--workdir", "/work", "--env", "HOME=/tmp",
		b.Image,
	}
}

// Run runs the box and removes it. An error means that the program could not be
// run or watched to its end, and says nothing about the program itself. When ctx
// ends, the box is removed and the error is ctx.Err().
func (b Box) Run(ctx context.Context) (ran Ran, err error) {
	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		return ran, err
	}
	name := "refault-drill-" + hex.EncodeToString(random)

	// Creating is not interrupted: a box made after its removal would be left.
	steady, done := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer done()
	create := exec.CommandContext(steady, "docker", append([]string{"create"}, b.options(name)...)...)
	if out, err := create.CombinedOutput(); err != nil {
		return ran, fmt.Errorf("Docker could not create the container: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	defer remove(ctx, name)
	if err := ctx.Err(); err != nil {
		return ran, err
	}

	limit := b.Time
	if limit == 0 {
		limit = BoxTime
	}
	running, stop := context.WithTimeout(ctx, limit)
	defer stop()
	out := &capped{full: stop}
	start := exec.CommandContext(running, "docker", "start", "--attach", name)
	start.Stdout, start.Stderr = out, out
	start.WaitDelay = 5 * time.Second
	runErr := start.Run()

	ran.Output = out.bytes()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return ran, ctx.Err()
	case out.over():
		ran.Stopped = StoppedByOutput
	case errors.Is(running.Err(), context.DeadlineExceeded):
		ran.Stopped = StoppedByTime
	case errors.As(runErr, &exit):
		ran.Exit = exit.ExitCode()
	case runErr != nil:
		return ran, fmt.Errorf("Docker could not run the container: %w", runErr)
	}
	return ran, nil
}

// remove also ends a box that is still running. One that has ended is gone
// already, and that is not worth reporting.
func remove(ctx context.Context, name string) {
	ctx, done := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer done()
	_ = exec.CommandContext(ctx, "docker", "rm", "--force", name).Run()
}

// capped keeps the first BoxOutput bytes and calls full when there are more.
type capped struct {
	mu       sync.Mutex
	kept     bytes.Buffer
	overflow bool
	full     func()
}

func (c *capped) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	room := BoxOutput - c.kept.Len()
	c.kept.Write(p[:min(room, len(p))])
	if len(p) > room && !c.overflow {
		c.overflow = true
		c.full()
	}
	return len(p), nil
}

func (c *capped) bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kept.Bytes()
}

func (c *capped) over() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.overflow
}

// HasImage reports whether the image is on this computer.
func HasImage(ctx context.Context, tag string) (bool, error) {
	out, err := exec.CommandContext(ctx, "docker", "image", "ls", "--quiet", tag).Output()
	if err != nil {
		return false, fmt.Errorf("Docker could not list its images: %w", err)
	}
	return len(bytes.TrimSpace(out)) > 0, nil
}

// Build builds the image of the Dockerfile in dir. This is when things are
// downloaded, never when a box runs.
func Build(ctx context.Context, tag, dir string, out io.Writer) error {
	c := exec.CommandContext(ctx, "docker", "build", "--tag", tag, dir)
	c.Stdout, c.Stderr = out, out
	if err := c.Run(); err != nil {
		return fmt.Errorf("the image %s could not be built: %w", tag, err)
	}
	return nil
}
