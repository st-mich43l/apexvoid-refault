package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/dockertest"
	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

const labID = "backups-that-never-ran"

func TestMain(m *testing.M) {
	dockertest.Main()
	os.Exit(m.Run())
}

// page stands for the learner's browser.
type page struct {
	t      *testing.T
	server *Server
	url    string
	cookie *http.Cookie
	docker *dockertest.Docker
}

// serve runs the interface on a real local port, with a stand-in for docker.
func serve(t *testing.T) *page {
	t.Helper()
	fake := dockertest.Install(t)
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	p := serveLabs(t, labs)
	p.docker = fake
	return p
}

func serveLabs(t *testing.T, labs []*lab.Lab) *page {
	t.Helper()
	home := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	ts := httptest.NewUnstartedServer(nil)
	s, err := newServer(ctx, Options{Labs: labs, Drills: drills(t), Home: home, Out: io.Discard}, ts.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if ts.Config.Handler, err = s.handler(); err != nil {
		t.Fatal(err)
	}
	ts.Start()
	t.Cleanup(func() {
		cancel()
		ts.Close()
		s.shells.Wait()
		s.jobs.wait.Wait()
	})
	p := &page{t: t, server: s, url: ts.URL}
	res := p.send(p.request("GET", "/?token="+s.guard.token, nil))
	if res.StatusCode != http.StatusSeeOther || len(res.Cookies()) != 1 {
		t.Fatalf("the start address gave %s and %d cookies", res.Status, len(res.Cookies()))
	}
	p.cookie = res.Cookies()[0]
	return p
}

// drills are those built into the program.
func drills(t *testing.T) []*drill.Drill {
	t.Helper()
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	roles, err := interview.LoadRoles(refault.Interviews, labs)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	list, err := drill.LoadAll(refault.Drills, ids)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// request is what the page of refault ui would send.
func (p *page) request(method, path string, body any) *http.Request {
	p.t.Helper()
	var data io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		data = strings.NewReader(b)
	default:
		encoded, err := json.Marshal(b)
		if err != nil {
			p.t.Fatal(err)
		}
		data = bytes.NewReader(encoded)
	}
	r, err := http.NewRequest(method, p.url+path, data)
	if err != nil {
		p.t.Fatal(err)
	}
	if p.cookie != nil {
		r.AddCookie(p.cookie)
	}
	if method != "GET" {
		r.Header.Set("Origin", p.url)
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func (p *page) send(r *http.Request) *http.Response {
	p.t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(r)
	if err != nil {
		p.t.Fatal(err)
	}
	b, err := io.ReadAll(res.Body)
	res.Body.Close()
	res.Body = io.NopCloser(bytes.NewReader(b))
	if err != nil {
		p.t.Fatal(err)
	}
	return res
}

// call makes a request and returns the status and the decoded reply.
func (p *page) call(method, path string, body any) (int, map[string]any) {
	p.t.Helper()
	res := p.send(p.request(method, path, body))
	raw, _ := io.ReadAll(res.Body)
	var out map[string]any
	if len(raw) > 0 && json.Unmarshal(raw, &out) != nil {
		out = map[string]any{"text": string(raw)}
	}
	return res.StatusCode, out
}

// ok makes a request that must succeed.
func (p *page) ok(method, path string, body any) map[string]any {
	p.t.Helper()
	status, out := p.call(method, path, body)
	if status >= 300 {
		p.t.Fatalf("%s %s: %d %v", method, path, status, out)
	}
	return out
}

// done starts a long action and waits for it.
func (p *page) done(path string, body any) map[string]any {
	p.t.Helper()
	p.ok("POST", path, body)
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		job := p.ok("GET", "/api/job", nil)["job"].(map[string]any)
		if job["running"] == false {
			return job
		}
		if time.Now().After(end) {
			p.t.Fatalf("%s did not finish: %v", path, job)
		}
	}
}

func (p *page) start(id string) {
	p.t.Helper()
	if job := p.done("/api/start", map[string]any{"lab": id, "agree": true}); job["error"] != nil {
		p.t.Fatalf("start %s: %v", id, job)
	}
}

func (p *page) workspace() string { return p.server.runner(nil).Workspace(labID) }
