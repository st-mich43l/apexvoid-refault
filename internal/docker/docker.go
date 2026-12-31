// Package docker runs one lab as an isolated Docker Compose project.
package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Project struct {
	Name string
	Dir  string
	Out  io.Writer
}

// Preflight reports the first missing requirement in plain words.
func Preflight(ctx context.Context) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return errors.New("Docker is not installed. Get it from https://docs.docker.com/get-docker/")
	}
	if err := exec.CommandContext(ctx, "docker", "compose", "version").Run(); err != nil {
		return errors.New("Docker Compose v2 is missing. Install the Docker Compose plugin")
	}
	if out, err := exec.CommandContext(ctx, "docker", "info").CombinedOutput(); err != nil {
		return fmt.Errorf("Docker is not running, or you do not have permission to use it:\n%s", lastLine(out))
	}
	return nil
}

func (p Project) command(ctx context.Context, args ...string) *exec.Cmd {
	base := []string{"compose", "--project-name", p.Name, "--project-directory", p.Dir,
		"--file", filepath.Join(p.Dir, "compose.yaml")}
	return exec.CommandContext(ctx, "docker", append(base, args...)...)
}

func (p Project) stream(ctx context.Context, args ...string) error {
	c := p.command(ctx, args...)
	c.Stdout, c.Stderr = p.Out, p.Out
	return c.Run()
}

// Up builds and starts the lab, including any change to a Dockerfile.
func (p Project) Up(ctx context.Context) error {
	return p.stream(ctx, "up", "--detach", "--build", "--remove-orphans")
}

// Start starts stopped containers as they are, without rebuilding them.
func (p Project) Start(ctx context.Context) error { return p.stream(ctx, "start") }

func (p Project) Stop(ctx context.Context) error { return p.stream(ctx, "stop") }

// Destroy removes the containers and all lab data.
func (p Project) Destroy(ctx context.Context) error {
	return p.stream(ctx, "down", "--volumes", "--remove-orphans")
}

// Remove destroys the project and the images that were built for it.
func (p Project) Remove(ctx context.Context) error {
	return p.stream(ctx, "down", "--volumes", "--remove-orphans", "--rmi", "local")
}

func (p Project) Status(ctx context.Context) error { return p.stream(ctx, "ps", "--all") }

func (p Project) Logs(ctx context.Context, services ...string) error {
	return p.stream(ctx, append([]string{"logs", "--tail", "100"}, services...)...)
}

func (p Project) Shell(ctx context.Context, service string) error {
	c := p.command(ctx, "exec", service, "sh")
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// Exec runs a check script and returns its output. A failed check returns
// passed=false; err is only set when the script could not run at all.
func (p Project) Exec(ctx context.Context, service, script string) (passed bool, output string, err error) {
	var buf bytes.Buffer
	c := p.command(ctx, "exec", "-T", service, "sh", "-c", script)
	c.Stdout, c.Stderr = &buf, &buf
	runErr := c.Run()
	output = strings.TrimSpace(buf.String())
	if runErr == nil {
		return true, output, nil
	}
	var exit *exec.ExitError
	if errors.As(runErr, &exit) && exit.ExitCode() == 1 && ctx.Err() == nil && !notRunning(output) {
		return false, output, nil
	}
	return false, output, fmt.Errorf("could not run in %q: %w\n%s", service, runErr, output)
}

// Probe runs a script and returns what it printed. Only a clean exit counts.
func (p Project) Probe(ctx context.Context, service, script string) (string, error) {
	var out, problems bytes.Buffer
	c := p.command(ctx, "exec", "-T", service, "sh", "-c", script)
	c.Stdout, c.Stderr = &out, &problems
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("could not run in %q: %w\n%s", service, err, strings.TrimSpace(problems.String()))
	}
	return out.String(), nil
}

func notRunning(output string) bool {
	return strings.Contains(output, "is not running") || strings.Contains(output, "no such service")
}

func lastLine(b []byte) string {
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	return lines[len(lines)-1]
}

// Services lists the services of the lab, whether or not they run.
func (p Project) Services(ctx context.Context) ([]string, error) {
	return p.list(ctx, "config", "--services")
}

// Running lists the services that are running.
func (p Project) Running(ctx context.Context) ([]string, error) {
	return p.list(ctx, "ps", "--services", "--status", "running")
}

// Container returns the id of the running container of a service.
func (p Project) Container(ctx context.Context, service string) (string, error) {
	ids, err := p.list(ctx, "ps", "--quiet", "--status", "running", service)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("%q is not running", service)
	}
	return ids[0], nil
}

// list runs a command that prints one item a line.
func (p Project) list(ctx context.Context, args ...string) ([]string, error) {
	var out, problems bytes.Buffer
	c := p.command(ctx, args...)
	c.Stdout, c.Stderr = &out, &problems
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("docker compose %s: %w\n%s", args[0], err, strings.TrimSpace(problems.String()))
	}
	return strings.Fields(out.String()), nil
}

// RecentLogs returns the last lines of the services, without colour.
func (p Project) RecentLogs(ctx context.Context, lines int, services ...string) (string, error) {
	var out bytes.Buffer
	args := append([]string{"logs", "--no-color", "--tail", fmt.Sprint(lines)}, services...)
	c := p.command(ctx, args...)
	c.Stdout, c.Stderr = &out, &out
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("could not read the logs: %w\n%s", err, strings.TrimSpace(out.String()))
	}
	return out.String(), nil
}
