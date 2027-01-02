package ui

// One test for each rule of the roadmap: a bad request is sent, and refused.

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// Every route of the API, so that a new one cannot be forgotten.
var routes = []string{
	"GET /", "GET /api/state", "GET /api/docker", "GET /api/job", "GET /api/lab", "GET /api/logs", "GET /api/files",
	"GET /api/file?path=compose.yaml", "PUT /api/file", "GET /api/terminal", "POST /api/start", "POST /api/stop",
	"POST /api/reset", "POST /api/check", "POST /api/predict", "POST /api/hint", "POST /api/answer",
	"POST /api/reveal", "POST /api/solution",
	"GET /api/drills", "GET /api/drill?id=" + codeDrill, "GET /api/drill/files?id=" + codeDrill,
	"GET /api/drill/file?id=" + codeDrill + "&path=retry.py", "PUT /api/drill/file", "POST /api/drill/start",
	"POST /api/drill/check", "POST /api/drill/cancel", "POST /api/drill/hint", "POST /api/drill/solution",
	"POST /api/drill/reset", "POST /api/drill/change", "POST /api/drill/explain", "POST /api/drill/undo",
}

func (p *page) each(change func(*http.Request), want int) {
	p.t.Helper()
	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		r := p.request(method, path, nil)
		change(r)
		if res := p.send(r); res.StatusCode != want {
			p.t.Errorf("%s: got %d, want %d", route, res.StatusCode, want)
		}
	}
}

func (p *page) untouched() {
	p.t.Helper()
	if calls := p.docker.Calls(); calls != "" {
		p.t.Errorf("docker was run:\n%s", calls)
	}
}

func TestAWrongHostIsRefused(t *testing.T) {
	p := serve(t)
	_, port, _ := net.SplitHostPort(p.server.guard.host)
	// A name that an attacker points at 127.0.0.1 is still not this address.
	for _, host := range []string{"localhost:" + port, "evil.example:" + port, "127.0.0.1", "127.0.0.1:1", "[::1]:" + port, "127.0.0.1:" + port + ".evil.example"} {
		p.each(func(r *http.Request) { r.Host = host }, http.StatusMisdirectedRequest)
	}
	p.untouched()
}

func TestAMissingOrWrongCookieIsRefused(t *testing.T) {
	p := serve(t)
	name := p.cookie.Name
	p.each(func(r *http.Request) { r.Header.Del("Cookie") }, http.StatusUnauthorized)
	p.each(func(r *http.Request) {
		r.Header.Set("Cookie", name+"="+strings.Repeat("0", 64))
	}, http.StatusUnauthorized)
	p.untouched()
}

func TestTheStartAddressWorksOnce(t *testing.T) {
	p := serve(t) // Used the token once.
	for _, token := range []string{p.server.guard.token, "wrong"} {
		r := p.request("GET", "/?token="+token, nil)
		r.Header.Del("Cookie")
		res := p.send(r)
		if res.StatusCode != http.StatusForbidden || len(res.Cookies()) != 0 {
			t.Errorf("token %.8s: %s with %d cookies", token, res.Status, len(res.Cookies()))
		}
	}
	if raw := p.cookie.Raw; !strings.Contains(raw, "HttpOnly") || !strings.Contains(raw, "SameSite=Strict") {
		t.Errorf("the cookie is %q", raw)
	}
}

func TestAWrongOrMissingOriginIsRefused(t *testing.T) {
	p := serve(t)
	_, port, _ := net.SplitHostPort(p.server.guard.host)
	for _, origin := range []string{"", "null", "http://evil.example", "http://localhost:" + port, "https://" + p.server.guard.host, p.url + ".evil.example"} {
		for _, route := range routes {
			method, path, _ := strings.Cut(route, " ")
			websocket := path == "/api/terminal"
			if method == "GET" && !websocket {
				continue
			}
			r := p.request(method, path, "{}")
			r.Header.Del("Origin")
			if origin != "" {
				r.Header.Set("Origin", origin)
			}
			if websocket {
				r.Header.Set("Connection", "Upgrade")
				r.Header.Set("Upgrade", "websocket")
				r.Header.Set("Sec-WebSocket-Version", "13")
				r.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
			}
			if res := p.send(r); res.StatusCode != http.StatusForbidden {
				t.Errorf("%s with Origin %q: got %d", route, origin, res.StatusCode)
			}
		}
	}
	p.untouched()
}

func TestNoCORSAndAStrictPolicy(t *testing.T) {
	p := serve(t)
	r := p.request("OPTIONS", "/api/start", nil)
	r.Header.Set("Origin", "http://evil.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	res := p.send(r)
	if res.StatusCode < 400 {
		t.Errorf("a preflight got %s", res.Status)
	}
	for _, res := range []*http.Response{res, p.send(p.request("GET", "/", nil)), p.send(p.request("GET", "/api/state", nil))} {
		for name := range res.Header {
			if strings.HasPrefix(name, "Access-Control-") {
				t.Errorf("a CORS header: %s", name)
			}
		}
		policy := res.Header.Get("Content-Security-Policy")
		if !strings.Contains(policy, "default-src 'self'") || !strings.Contains(policy, "script-src 'self';") || !strings.Contains(policy, "frame-ancestors 'none'") {
			t.Errorf("the policy is %q", policy)
		}
	}
}

func TestAFormCannotChangeAnything(t *testing.T) {
	p := serve(t)
	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		if method == "GET" {
			continue
		}
		r := p.request(method, path, `{"lab":"`+labID+`","id":"`+codeDrill+`"}`)
		r.Header.Set("Content-Type", "text/plain")
		// A lab's actions other than a start need an active lab first.
		if res := p.send(r); res.StatusCode != http.StatusUnsupportedMediaType && res.StatusCode != http.StatusConflict {
			t.Errorf("%s: got %s", route, res.Status)
		}
	}
	p.untouched()
}

// outside is a file next to the workspace that no request may reach.
func (p *page) outside() string {
	p.t.Helper()
	name := filepath.Join(filepath.Dir(p.workspace()), "secret.txt")
	if err := os.WriteFile(name, []byte("secret"), 0o600); err != nil {
		p.t.Fatal(err)
	}
	return name
}

func (p *page) refused(path string) {
	p.t.Helper()
	status, out := p.call("GET", "/api/file?path="+strings.ReplaceAll(strings.ReplaceAll(path, "\\", "%5C"), " ", "%20"), nil)
	if status < 400 || strings.Contains(asText(out), "secret") {
		p.t.Errorf("read %q: %d %v", path, status, out)
	}
	for _, force := range []bool{false, true} {
		status, out := p.call("PUT", "/api/file", map[string]any{"path": path, "content": "overwritten", "force": force})
		if status < 400 {
			p.t.Errorf("wrote %q (force %v): %d %v", path, force, status, out)
		}
	}
}

func TestPathsThatLeaveTheWorkspaceAreRefused(t *testing.T) {
	p := serve(t)
	p.start(labID)
	secret := p.outside()
	for _, path := range []string{"../secret.txt", "../../state.json", "backup/../../secret.txt", "backup/../../../etc/passwd", "/etc/passwd", secret, `..\secret.txt`, `backup\..\..\secret.txt`, "", ".", "..", "backup"} {
		p.refused(path)
	}
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Errorf("the file outside now holds %q", b)
	}
}

func TestLinksThatLeadOutsideAreRefused(t *testing.T) {
	p := serve(t)
	p.start(labID)
	secret := p.outside()
	dir := p.workspace()
	for link, target := range map[string]string{
		"link.txt":     secret,
		"relative.txt": filepath.Join("..", "secret.txt"),
		"folder":       filepath.Dir(secret),
	} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Skip("cannot make links here:", err)
		}
	}
	for _, path := range []string{"link.txt", "relative.txt", "folder/secret.txt"} {
		p.refused(path)
	}
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Errorf("the file outside now holds %q", b)
	}
	// A link is not offered either.
	for _, name := range p.ok("GET", "/api/files", nil)["files"].([]any) {
		if strings.Contains(name.(string), "link") || strings.Contains(name.(string), "secret") {
			t.Errorf("listed %q", name)
		}
	}
}

func TestOversizedFilesAreRefused(t *testing.T) {
	p := serve(t)
	p.start(labID)
	big := strings.Repeat("a", maxFile+1)
	if err := os.WriteFile(filepath.Join(p.workspace(), "big.txt"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	if status, _ := p.call("GET", "/api/file?path=big.txt", nil); status != http.StatusRequestEntityTooLarge {
		t.Errorf("reading it: %d", status)
	}
	for name, content := range map[string]string{"one byte over": big, "a huge body": strings.Repeat("a", 7*maxFile)} {
		if status, _ := p.call("PUT", "/api/file", map[string]any{"path": "compose.yaml", "content": content, "force": true}); status != http.StatusRequestEntityTooLarge {
			t.Errorf("writing %s: %d", name, status)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(p.workspace(), "compose.yaml")); strings.HasPrefix(string(b), "aaa") {
		t.Error("it was written")
	}
}

func TestATerminalOutsideTheActiveLabIsRefused(t *testing.T) {
	p := serve(t)
	dial := func(service string) (int, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		socket, res, err := websocket.Dial(ctx, p.url+"/api/terminal?service="+service, &websocket.DialOptions{
			HTTPHeader: http.Header{"Cookie": {p.cookie.Name + "=" + p.cookie.Value}, "Origin": {p.url}},
		})
		if err == nil {
			socket.CloseNow()
		}
		if res == nil {
			t.Fatal(err)
		}
		if res.Body != nil {
			_, _ = io.Copy(io.Discard, res.Body)
		}
		return res.StatusCode, err
	}
	if status, err := dial("backup"); err == nil || status != http.StatusConflict {
		t.Errorf("without a lab: %d %v", status, err)
	}
	p.start(labID)
	p.docker.Set("running", "c0ffee\n")
	for _, service := range []string{"web", "refault-other-db-1", "--privileged", "..%2Fdb", "backup%20db", "c0ffee"} {
		if status, err := dial(service); err == nil || status != http.StatusNotFound {
			t.Errorf("service %q: %d %v", service, status, err)
		}
	}
	if engine := p.docker.Engine(); engine != "" {
		t.Errorf("the Engine was asked:\n%s", engine)
	}
	for _, service := range []string{"--follow", "web"} {
		if status, _ := p.call("GET", "/api/logs?service="+service, nil); status != http.StatusNotFound {
			t.Errorf("logs of %q: %d", service, status)
		}
	}
}

func TestItListensOnTheLocalAddressOnly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	opened := make(chan string, 1)
	var out strings.Builder
	served := make(chan error)
	home := t.TempDir()
	go func() {
		served <- Serve(ctx, Options{Home: home, Out: &out, Opened: func(url string) { opened <- url }})
	}()
	address := <-opened
	if !strings.HasPrefix(address, "http://127.0.0.1:") || !strings.Contains(address, "/?token=") {
		t.Errorf("opened %s", address)
	}
	cancel()
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	if said := out.String(); !strings.Contains(said, "Press Ctrl+C to stop.") || !strings.Contains(said, "Stopped `refault ui`.") || strings.Contains(said, "token") {
		t.Errorf("said:\n%s", said)
	}
}
