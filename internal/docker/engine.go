package docker

// A terminal needs a TTY, which `docker compose exec` only gives to a real
// terminal. So it is opened through the Docker Engine API. `docker system
// dial-stdio` carries the connection, wherever the learner's Docker context
// points: a socket, a Windows pipe, TCP with TLS or SSH.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// pipe is one connection to the Docker Engine.
type pipe struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	out      *bufio.Reader
	problems bytes.Buffer
	once     sync.Once
}

func dial() (*pipe, error) {
	p := &pipe{cmd: exec.Command("docker", "system", "dial-stdio")}
	p.cmd.Stderr = &p.problems
	in, err := p.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := p.cmd.Start(); err != nil {
		return nil, fmt.Errorf("could not reach Docker: %w", err)
	}
	p.in, p.out = in, bufio.NewReader(out)
	return p, nil
}

func (p *pipe) Close() error {
	p.once.Do(func() {
		_ = p.in.Close()
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
	})
	return nil
}

// send makes one request. With upgrade, the connection carries the stream of an
// exec afterwards.
func (p *pipe) send(ctx context.Context, method, path string, body any, upgrade bool) (*http.Response, error) {
	stop := context.AfterFunc(ctx, func() { _ = p.Close() })
	defer stop()
	data := []byte{}
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, "http://docker"+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if upgrade {
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "tcp")
	} else {
		req.Close = true
	}
	if err := req.Write(p.in); err != nil {
		return nil, fmt.Errorf("could not reach Docker: %w", err)
	}
	res, err := http.ReadResponse(p.out, req)
	if err != nil {
		_ = p.Close() // Waits, so that what the command said is complete.
		return nil, fmt.Errorf("could not reach Docker: %w %s", err, strings.TrimSpace(p.problems.String()))
	}
	return res, nil
}

// call makes one request and reads the answer.
func call(ctx context.Context, method, path string, body, into any) error {
	p, err := dial()
	if err != nil {
		return err
	}
	defer p.Close()
	res, err := p.send(ctx, method, path, body, false)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var problem struct{ Message string }
		_ = json.NewDecoder(res.Body).Decode(&problem)
		return fmt.Errorf("Docker refused: %s %s", res.Status, problem.Message)
	}
	if into == nil {
		return nil
	}
	return json.NewDecoder(res.Body).Decode(into)
}

// Terminal is a shell with a TTY inside a service of a lab.
type Terminal struct {
	project Project
	service string
	exec    string // The Engine's id of the shell.
	mark    string // Set in the shell's environment, to find its processes.
	stream  *pipe
}

// Terminal opens a shell in a running service.
func (p Project) Terminal(ctx context.Context, service string, cols, rows int) (*Terminal, error) {
	container, err := p.Container(ctx, service)
	if err != nil {
		return nil, err
	}
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	t := &Terminal{project: p, service: service, mark: hex.EncodeToString(random)}

	var created struct{ ID string }
	err = call(ctx, http.MethodPost, "/containers/"+container+"/exec", map[string]any{
		"AttachStdin": true, "AttachStdout": true, "AttachStderr": true, "Tty": true,
		"Cmd": []string{"sh"},
		"Env": []string{"TERM=xterm-256color", "REFAULT_TERMINAL=" + t.mark},
	}, &created)
	if err != nil {
		return nil, err
	}
	t.exec = created.ID

	if t.stream, err = dial(); err != nil {
		return nil, err
	}
	res, err := t.stream.send(ctx, http.MethodPost, "/exec/"+t.exec+"/start", map[string]any{"Detach": false, "Tty": true}, true)
	if err != nil {
		t.stream.Close()
		return nil, err
	}
	if res.StatusCode != http.StatusSwitchingProtocols && res.StatusCode != http.StatusOK {
		t.stream.Close()
		return nil, errors.New("Docker refused to open a shell: " + res.Status)
	}
	_ = t.Resize(ctx, cols, rows) // The shell works without it.
	return t, nil
}

// Read returns what the shell prints. It ends when the shell does.
func (t *Terminal) Read(b []byte) (int, error) { return t.stream.out.Read(b) }

// Write types into the shell.
func (t *Terminal) Write(b []byte) (int, error) { return t.stream.in.Write(b) }

func (t *Terminal) Resize(ctx context.Context, cols, rows int) error {
	if cols < 1 || rows < 1 || cols > 1000 || rows > 1000 {
		return errors.New("not a terminal size")
	}
	return call(ctx, http.MethodPost, fmt.Sprintf("/exec/%s/resize?w=%d&h=%d", t.exec, cols, rows), nil, nil)
}

// Close ends the shell and everything started in it. Docker leaves them running
// when the connection goes, so they are found by the mark and stopped.
func (t *Terminal) Close() error {
	defer t.stream.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var running struct{ Running bool }
	if err := call(ctx, http.MethodGet, "/exec/"+t.exec+"/json", nil, &running); err == nil && !running.Running {
		return nil // The learner typed "exit".
	}
	// The mark is made of hexadecimal digits, so it is safe inside the script.
	script := `mine() { for p in /proc/[0-9]*; do tr '\000' '\n' < "$p/environ" 2>/dev/null | grep -qx 'REFAULT_TERMINAL=` + t.mark + `' && echo "${p#/proc/}"; done; }
kill -HUP $(mine) 2>/dev/null
sleep 1
kill -KILL $(mine) 2>/dev/null
true`
	_, err := t.project.Probe(ctx, t.service, script)
	return err
}
