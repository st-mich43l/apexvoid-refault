package ui

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/runner"
)

func TestALabFromStartToComparison(t *testing.T) {
	p := serve(t)
	p.docker.Set("version", "15")
	p.docker.Set("size", "0")
	p.docker.Set("check", "1")
	p.docker.Set("running", "backup\ndb\n")

	if state := p.ok("GET", "/api/state", nil); state["active"] != "" || len(state["labs"].([]any)) < 20 {
		t.Fatalf("got %v", state["active"])
	}
	if status, _ := p.call("GET", "/api/lab", nil); status != http.StatusConflict {
		t.Fatalf("a lab without a start: %d", status)
	}
	p.start(labID)

	view := p.ok("GET", "/api/lab", nil)
	if view["workspace"] != p.workspace() || view["shell"] != "backup" || !strings.Contains(view["brief"].(string), "Paperlane") {
		t.Errorf("got %v", view)
	}
	if out := p.ok("POST", "/api/answer", map[string]any{"id": "dump-size", "value": "0"}); out["correct"] != true {
		t.Errorf("got %v", out)
	}
	if out := p.ok("POST", "/api/reveal", map[string]any{"id": "pg-dump-version"}); out["answer"] != "15" {
		t.Errorf("got %v", out)
	}

	job := p.done("/api/check", map[string]any{})
	if job["error"] != nil || !strings.Contains(job["output"].(string), "FAIL") {
		t.Fatalf("got %v", job)
	}
	last := p.ok("GET", "/api/lab", nil)["lastCheck"].(map[string]any)
	if last["failed"].(float64) == 0 || !strings.Contains(asText(last), "output") {
		t.Errorf("the failure is not shown in full: %v", last)
	}

	// The editor: read, save, and notice a change made meanwhile.
	found := p.ok("GET", "/api/file?path=backup/backup.sh", nil)
	saved := p.ok("PUT", "/api/file", map[string]any{"path": "backup/backup.sh", "content": "mine\n", "base": found["hash"]})
	onDisk := filepath.Join(p.workspace(), "backup", "backup.sh")
	if err := os.WriteFile(onDisk, []byte("theirs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status, out := p.call("PUT", "/api/file", map[string]any{"path": "backup/backup.sh", "content": "mine again\n", "base": saved["hash"]})
	if status != http.StatusConflict || out["changed"] != true {
		t.Errorf("a change on disk was not noticed: %d %v", status, out)
	}
	if b, _ := os.ReadFile(onDisk); string(b) != "theirs\n" {
		t.Errorf("it was overwritten without being asked: %q", b)
	}
	p.ok("PUT", "/api/file", map[string]any{"path": "backup/backup.sh", "content": "mine again\n", "base": saved["hash"], "force": true})

	p.docker.Set("check", "0")
	if job := p.done("/api/check", map[string]any{}); job["error"] != nil {
		t.Fatalf("got %v", job)
	}
	if view := p.ok("GET", "/api/lab", nil); view["passed"] != true || view["outcome"] != "solved after seeing the answer" {
		t.Errorf("passed=%v outcome=%v", view["passed"], view["outcome"])
	}
	// Passed, so no confirmation is asked.
	compared := p.ok("POST", "/api/solution", map[string]any{})
	if compared["passed"] != true || !strings.Contains(asText(compared["files"]), "mine again") || compared["postmortem"] == "" {
		t.Errorf("got %v", compared)
	}

	status, out = p.call("POST", "/api/reset", map[string]any{})
	if status != http.StatusConflict || out["confirm"] != runner.ConfirmReset(p.workspace()) {
		t.Fatalf("reset without a yes: %d %v", status, out)
	}
	if job := p.done("/api/reset", map[string]any{"confirm": true}); job["error"] != nil {
		t.Fatalf("got %v", job)
	}
	view = p.ok("GET", "/api/lab", nil)
	if view["passed"] != false || view["lastCheck"] != nil {
		t.Errorf("reset kept the result: %v", view["passed"])
	}
	if job := p.done("/api/stop", map[string]any{}); job["error"] != nil {
		t.Fatalf("got %v", job)
	}
}

func TestOneActionRunsAtATime(t *testing.T) {
	p := serve(t)
	p.start(labID)
	p.docker.Set("slow", "1s") // Resuming it now takes a while.
	p.ok("POST", "/api/start", map[string]any{"lab": labID})
	for _, path := range []string{"/api/check", "/api/stop", "/api/start"} {
		status, out := p.call("POST", path, map[string]any{"lab": labID})
		if status != http.StatusConflict || !strings.Contains(asText(out), "has finished") {
			t.Errorf("%s during a start: %d %v", path, status, out)
		}
	}
}

func TestALabWithWidePermissionsWaitsForConsent(t *testing.T) {
	p := serve(t)
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	var elevated *lab.Lab
	for _, l := range labs {
		if l.Elevated {
			elevated = l
			break
		}
	}
	if elevated == nil {
		t.Skip("no lab asks for wide permissions")
	}
	status, out := p.call("POST", "/api/start", map[string]any{"lab": elevated.ID})
	if status != http.StatusConflict || out["consent"] != runner.Consent("This lab") {
		t.Fatalf("got %d %v", status, out)
	}
	if calls := p.docker.Calls(); calls != "" {
		t.Errorf("docker ran before consent:\n%s", calls)
	}
	if _, err := os.Stat(p.server.runner(nil).Workspace(elevated.ID)); err == nil {
		t.Error("files were written before consent")
	}
	p.start(elevated.ID) // Agrees.
}

func TestTheTerminalIsJoinedToTheShell(t *testing.T) {
	p := serve(t)
	p.start(labID)
	p.docker.Set("running", "c0ffee\n")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, p.url+"/api/terminal?cols=100&rows=30", &websocket.DialOptions{
		HTTPHeader: http.Header{"Cookie": {p.cookie.Name + "=" + p.cookie.Value}, "Origin": {p.url}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()
	send := func(kind websocket.MessageType, text string) {
		if err := socket.Write(ctx, kind, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	send(websocket.MessageText, `{"cols":120,"rows":40}`)
	send(websocket.MessageBinary, "echo hello")
	var got strings.Builder
	for !strings.Contains(got.String(), "echo hello") {
		_, data, err := socket.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got.Write(data)
	}
	socket.Close(websocket.StatusNormalClosure, "")

	// Closing the tab ends the shell and what it started.
	for end := time.Now().Add(15 * time.Second); !strings.Contains(p.docker.Calls(), "REFAULT_TERMINAL="); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("the shell was not ended:\n%s", p.docker.Calls())
		}
	}
	engine := p.docker.Engine()
	for _, want := range []string{"POST /containers/c0ffee/exec ", `"Tty":true`, "REFAULT_TERMINAL=", "POST /exec/shell1/start", "resize?w=100&h=30", "resize?w=120&h=40"} {
		if !strings.Contains(engine, want) {
			t.Errorf("the Engine was not asked for %q:\n%s", want, engine)
		}
	}
}

func TestDockerTroubleIsNamed(t *testing.T) {
	for said, kind := range map[string]string{
		"Docker is not installed. Get it from https://docs.docker.com/get-docker/":      "docker-missing",
		"Docker is not running, or you do not have permission to use it:\nrefused":      "docker-stopped",
		"write /var/lib/docker/x: no space left on device":                              "disk",
		"fork/exec: cannot allocate memory":                                             "memory",
		"process \"/bin/sh -c go build\" did not complete successfully: exit code: 137": "memory",
		"the service is unhealthy":                                                      "",
	} {
		got := classify(said, 512, true)
		if kind == "" && got != nil || kind != "" && (got == nil || got.Kind != kind || got.Next == "") {
			t.Errorf("%q: got %+v", said, got)
		}
	}
	if classify("no space left on device", 0, false) != nil {
		t.Error("a success was called a problem")
	}
}
