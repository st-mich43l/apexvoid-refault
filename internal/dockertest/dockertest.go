// Package dockertest is a stand-in for the docker command, for tests on every
// system. The test binary itself plays docker: call Main first in TestMain.
package dockertest

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const variable = "REFAULT_FAKE_DOCKER"

// Main plays docker, and exits, when the test binary was started under that name.
func Main() {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe")
	if dir := os.Getenv(variable); dir != "" && name == "docker" {
		os.Exit(play(dir, os.Args[1:]))
	}
}

// Docker is the stand-in of one test. What it does is set by files in a folder.
type Docker struct {
	t   testing.TB
	dir string
}

// Install puts the stand-in first on PATH for the length of a test.
//
// Settings, each a file in the folder:
//
//	check    the exit status of anything run in a service (default 0)
//	strict   nothing can be run in a service before "up"
//	version  what the pg_dump version probe prints
//	size     what the newest-file probe prints
//	slow     how long "up" takes, as a Go duration
//	services what "config --services" lists (default app and backup)
//	running  what "ps" lists
//	image    "image ls" finds an image
//	nocreate "create" fails
//	box      what an attached "start" of a drill's container prints
//	boxexit  the exit status of that container (default 0)
//	boxslow  how long it runs first, as a Go duration
//
// "system dial-stdio" is a small Docker Engine whose shells echo what is typed.
func Install(t testing.TB) *Docker {
	t.Helper()
	bin, dir := t.TempDir(), t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(bin, "docker")
	if runtime.GOOS == "windows" {
		target += ".exe"
	}
	if err := link(self, target); err != nil {
		t.Fatal(err)
	}
	t.Setenv(variable, dir)
	// Built with the race detector, a program waits a second before it exits.
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return &Docker{t, dir}
}

func link(from, to string) error {
	if os.Link(from, to) == nil {
		return nil
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}

// Dir is where the settings are.
func (d *Docker) Dir() string { return d.dir }

// Set changes one setting.
func (d *Docker) Set(name, value string) {
	d.t.Helper()
	if err := os.WriteFile(filepath.Join(d.dir, name), []byte(value), 0o644); err != nil {
		d.t.Fatal(err)
	}
}

// Calls is every command line docker was given, one a line.
func (d *Docker) Calls() string {
	b, _ := os.ReadFile(filepath.Join(d.dir, "calls"))
	return string(b)
}

func play(dir string, args []string) int {
	read := func(name string) (string, bool) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		return string(b), err == nil
	}
	calls, err := os.OpenFile(filepath.Join(dir, "calls"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		fmt.Fprintln(calls, strings.Join(args, " "))
		calls.Close()
	}
	line := " " + strings.Join(args, " ") + " "
	switch {
	case line == " system dial-stdio ":
		return engine(dir)
	case strings.HasPrefix(line, " image ls "):
		if _, ok := read("image"); ok {
			fmt.Println("0123456789ab")
		}
	case strings.HasPrefix(line, " build "), strings.HasPrefix(line, " rm "):
	case strings.HasPrefix(line, " create "):
		if _, fails := read("nocreate"); fails {
			fmt.Fprintln(os.Stderr, "Error response from daemon: no space left on device")
			return 1
		}
	case strings.HasPrefix(line, " start --attach "):
		if value, ok := read("boxslow"); ok {
			wait, _ := time.ParseDuration(value)
			time.Sleep(wait)
		}
		output, _ := read("box")
		fmt.Print(output)
		value, _ := read("boxexit")
		status, _ := strconv.Atoi(strings.TrimSpace(value))
		return status
	case strings.Contains(line, " config --services "):
		services, ok := read("services")
		if !ok {
			services = "app\nbackup\n"
		}
		fmt.Print(services)
	case strings.Contains(line, " ps "):
		running, _ := read("running")
		fmt.Print(running)
	case strings.Contains(line, " up "):
		if value, ok := read("slow"); ok {
			wait, _ := time.ParseDuration(value)
			time.Sleep(wait)
		}
		_ = os.WriteFile(filepath.Join(dir, "up"), nil, 0o600)
	case strings.Contains(line, " exec "):
		if _, strict := read("strict"); strict {
			if _, up := read("up"); !up {
				fmt.Fprintln(os.Stderr, `service "backup" is not running`)
				return 1
			}
		}
		script := args[len(args)-1]
		for text, name := range map[string]string{"pg_dump --version": "version", "newest file": "size"} {
			if value, ok := read(name); ok && strings.Contains(script, text) {
				fmt.Print(value)
				return 0
			}
		}
		fmt.Println("output")
		value, _ := read("check")
		status, _ := strconv.Atoi(strings.TrimSpace(value))
		return status
	}
	return 0
}

// engine answers one request of the Docker Engine API on stdin and stdout.
func engine(dir string) int {
	in := bufio.NewReader(os.Stdin)
	request, err := http.ReadRequest(in)
	if err != nil {
		return 1
	}
	body, _ := io.ReadAll(request.Body)
	log, err := os.OpenFile(filepath.Join(dir, "engine"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		fmt.Fprintf(log, "%s %s %s\n", request.Method, request.URL.RequestURI(), body)
		log.Close()
	}
	reply := func(status, body string) {
		fmt.Printf("HTTP/1.1 %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, len(body), body)
	}
	switch path := request.URL.Path; {
	case strings.HasSuffix(path, "/start"):
		fmt.Print("HTTP/1.1 101 UPGRADED\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
		b := make([]byte, 4096)
		for {
			n, err := in.Read(b)
			if bytes.Contains(b[:n], []byte("exit")) {
				return 0
			}
			os.Stdout.Write(b[:n])
			if err != nil {
				return 0
			}
		}
	case strings.HasSuffix(path, "/exec"):
		reply("201 Created", `{"Id":"shell1"}`)
	case strings.HasSuffix(path, "/json"):
		reply("200 OK", `{"Running":true}`)
	default:
		reply("200 OK", "")
	}
	return 0
}

// Engine is every request made of the Engine, one a line.
func (d *Docker) Engine() string {
	b, _ := os.ReadFile(filepath.Join(d.dir, "engine"))
	return string(b)
}
