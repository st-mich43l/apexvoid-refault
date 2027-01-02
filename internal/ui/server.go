// Package ui is `refault ui`: a lab or a drill on one page, served to the
// learner's own browser.
package ui

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/runner"
)

// The interface, built from web/ui and committed, so that `go install` needs no
// Node.
//
//go:embed all:dist
var dist embed.FS

type Options struct {
	Labs   []*lab.Lab
	Drills []*drill.Drill
	Home   string
	Out    io.Writer
	NoOpen bool // Print the address instead of opening the browser.

	// Opened, when set, receives the address to open instead. Tests set it.
	Opened func(url string)
}

type Server struct {
	labs   []*lab.Lab
	drills *drill.Runner
	home   string
	guard  *guard
	ctx    context.Context // Ends when the server stops.

	out io.Writer

	jobs      jobs
	terminals terminals
	shells    sync.WaitGroup

	mu        sync.Mutex
	last      map[string]*checked      // The last check of each lab, while the server runs.
	lastDrill map[string]*drillChecked // The same of each drill.
	saved     sync.Mutex               // One save of a file at a time.
}

func newServer(ctx context.Context, o Options, host string) (*Server, error) {
	g, err := newGuard(host)
	if err != nil {
		return nil, err
	}
	return &Server{labs: o.Labs, drills: &drill.Runner{Drills: o.Drills, Home: o.Home}, home: o.Home, out: o.Out, guard: g, ctx: ctx,
		last: map[string]*checked{}, lastDrill: map[string]*drillChecked{}}, nil
}

func (s *Server) runner(out io.Writer) *runner.Runner {
	if out == nil {
		out = io.Discard
	}
	return &runner.Runner{Labs: s.labs, Home: s.home, Out: out}
}

func (s *Server) handler() (http.Handler, error) {
	assets, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(assets))
	s.routes(mux)
	return s.guard.wrap(mux), nil
}

// Serve runs the interface until ctx ends. It listens on 127.0.0.1 only, on a
// port the system picks.
func Serve(ctx context.Context, o Options) error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s, err := newServer(ctx, o, listener.Addr().String())
	if err != nil {
		listener.Close()
		return err
	}
	handler, err := s.handler()
	if err != nil {
		listener.Close()
		return err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second, MaxHeaderBytes: 32 << 10}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()

	address := s.guard.origin() + "/?token=" + s.guard.token
	fmt.Fprintf(o.Out, "Refault is running at %s\n", s.guard.origin())
	switch {
	case o.Opened != nil:
		o.Opened(address)
	case !o.NoOpen && open(address) == nil:
		fmt.Fprintln(o.Out, "Opening your browser. If nothing happens, stop this and run `refault ui --no-open`.")
	default:
		fmt.Fprintf(o.Out, "Open this address in your browser. It works once:\n  %s\n", address)
	}
	fmt.Fprintln(o.Out, "Press Ctrl+C to stop.")

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	quick, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	_ = server.Shutdown(quick)
	_ = server.Close()
	s.shells.Wait() // Each open terminal ends its shell.
	s.jobs.wait.Wait()
	fmt.Fprintln(o.Out, "\nStopped `refault ui`.")
	s.sayWhatRuns()
	return nil
}

// sayWhatRuns tells the learner that the lab is left running.
func (s *Server) sayWhatRuns() {
	l, err := s.active()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	running, err := s.runner(nil).Project(l).Running(ctx)
	if err == nil && len(running) > 0 {
		fmt.Fprintf(s.out, "%q is left running. `refault stop` stops it.\n", l.Title)
	}
}

func (s *Server) active() (*lab.Lab, error) {
	l, err := s.runner(nil).Active()
	if errors.Is(err, runner.ErrNoActive) || errors.Is(err, runner.ErrUnknownLab) {
		return nil, errors.New("no lab is started")
	}
	return l, err
}

// open asks the system to show the address in the default browser.
func open(address string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", address)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	default:
		c = exec.Command("xdg-open", address)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
