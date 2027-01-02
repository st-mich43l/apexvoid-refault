package ui

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const (
	codeDrill    = "labels-lost-to-a-hiccup"
	testingDrill = "untested-backup-cleanup"
	designDrill  = "orders-lost-with-a-data-centre"
)

func (p *page) drill(id string) map[string]any {
	p.t.Helper()
	return p.ok("GET", "/api/drill?id="+id, nil)
}

// act posts an action on a drill.
func (p *page) act(action, id string, more map[string]any) (int, map[string]any) {
	p.t.Helper()
	body := map[string]any{"id": id}
	for k, v := range more {
		body[k] = v
	}
	return p.call("POST", "/api/drill/"+action, body)
}

// startDrill starts a drill whose image the stand-in says is built.
func (p *page) startDrill(id string) {
	p.t.Helper()
	p.docker.Set("image", "")
	if job := p.done("/api/drill/start", map[string]any{"id": id}); job["error"] != nil {
		p.t.Fatalf("start %s: %v", id, job)
	}
}

func (p *page) drillDir(id string) string { return p.server.drills.Workspace(id) }

// ran is what a box prints when the tests ran and one of them reported.
const ran = "@refault build\n@refault test\n@refault case test_returns_the_first_answer\n" +
	"=== RUN   test_returns_the_first_answer\n    input: \x1b[31mone call\x1b[0m\n--- FAIL: test_returns_the_first_answer\n" +
	"@refault end test_returns_the_first_answer 1\n@refault done\n"

func TestADrillTellsNothingBeforeItIsAsked(t *testing.T) {
	p := serve(t)
	d, err := p.server.drills.Find(testingDrill)
	if err != nil {
		t.Fatal(err)
	}
	secrets := append([]string{}, d.Hints...)
	for _, b := range d.Broken {
		secrets = append(secrets, b.Name, b.Why)
	}
	for _, change := range d.Solution {
		secrets = append(secrets, change.Why)
	}
	quiet := func(what string, body any) {
		t.Helper()
		said := asText(body)
		for _, secret := range secrets {
			if strings.Contains(said, secret) {
				t.Errorf("%s tells %q", what, secret)
			}
		}
	}
	quiet("the list", p.ok("GET", "/api/drills", nil))
	quiet("a drill not started", p.drill(testingDrill))
	for _, action := range []string{"hint", "solution", "reset", "check"} {
		status, out := p.act(action, testingDrill, map[string]any{"confirm": true})
		if action != "check" && status != http.StatusConflict {
			t.Errorf("%s before a start: %d %v", action, status, out)
		}
		quiet(action, out)
	}
	p.startDrill(testingDrill)
	quiet("a drill started", p.drill(testingDrill))

	_, hint := p.act("hint", testingDrill, nil)
	if hint["text"] != d.Hints[0] {
		t.Errorf("the hint is %v", hint)
	}
	if got := p.drill(testingDrill)["hints"].([]any); len(got) != 1 {
		t.Errorf("one hint taken, %d shown", len(got))
	}
	status, asked := p.act("solution", testingDrill, nil)
	if status != http.StatusConflict || asked["confirm"] == nil {
		t.Errorf("the reference without a yes: %d %v", status, asked)
	}
	secrets = secrets[len(d.Hints):]
	quiet("the question", asked)
	status, shown := p.act("solution", testingDrill, map[string]any{"confirm": true})
	if status != http.StatusOK || len(shown["broken"].([]any)) < len(d.Broken) || len(shown["files"].([]any)) == 0 {
		t.Errorf("the reference: %d %v", status, shown)
	}
}

func TestACheckShowsTheLastResultUntilAReset(t *testing.T) {
	p := serve(t)
	p.startDrill(codeDrill)
	p.docker.Set("box", ran)
	if job := p.done("/api/drill/check", map[string]any{"id": codeDrill}); job["error"] != nil || job["drill"] != codeDrill {
		t.Fatalf("%v", job)
	}
	result := p.drill(codeDrill)["lastCheck"].(map[string]any)
	first := result["cases"].([]any)[0].(map[string]any)
	// What the program printed is cleaned, and is text.
	if result["passed"] != false || first["status"] != "failed" || first["message"] != "input: one call" {
		t.Errorf("%v", result)
	}
	// A lab's question is not held up by a drill's check, and a lab check is.
	if kind, busy := p.server.jobs.busy(); busy {
		t.Errorf("a finished drill %s counts as a lab's", kind)
	}

	status, asked := p.act("reset", codeDrill, nil)
	if status != http.StatusConflict || !strings.Contains(asked["confirm"].(string), p.drillDir(codeDrill)) {
		t.Errorf("reset without a yes: %d %v", status, asked)
	}
	// As a terminal would: the result on the page was of other files.
	d, _ := p.server.drills.Find(codeDrill)
	if err := p.server.drills.Reset(d); err != nil {
		t.Fatal(err)
	}
	if last := p.drill(codeDrill)["lastCheck"]; last != nil {
		t.Errorf("the result outlived a reset: %v", last)
	}
}

func TestACheckCanBeCancelled(t *testing.T) {
	p := serve(t)
	p.startDrill(codeDrill)
	if status, _ := p.call("POST", "/api/drill/cancel", "{}"); status != http.StatusConflict {
		t.Errorf("nothing to cancel: %d", status)
	}
	p.docker.Set("boxslow", "30s")
	p.ok("POST", "/api/drill/check", map[string]any{"id": codeDrill})
	for end := time.Now().Add(10 * time.Second); !strings.Contains(p.docker.Calls(), "start --attach"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the container did not start")
		}
	}
	if status, out := p.act("reset", codeDrill, map[string]any{"confirm": true}); status != http.StatusConflict {
		t.Errorf("reset while its check runs: %d %v", status, out)
	}
	if status, out := p.call("POST", "/api/drill/check", map[string]any{"id": codeDrill}); status != http.StatusConflict {
		t.Errorf("a second check: %d %v", status, out)
	}
	began := time.Now()
	p.ok("POST", "/api/drill/cancel", "{}")
	p.server.jobs.wait.Wait()
	job := p.ok("GET", "/api/job", nil)["job"].(map[string]any)
	if job["running"] != false || !strings.Contains(asText(job["error"]), "cancelled") || job["problem"] != nil || time.Since(began) > 20*time.Second {
		t.Errorf("%v after %s", job, time.Since(began))
	}
	if !strings.Contains(p.docker.Calls(), "rm --force refault-drill-") {
		t.Errorf("the container was not removed:\n%s", p.docker.Calls())
	}
	if view := p.drill(codeDrill); view["lastCheck"] != nil || view["passed"] != false {
		t.Errorf("something was recorded: %v", view)
	}
}

func TestACheckWithoutTheImageBuildsNothing(t *testing.T) {
	p := serve(t)
	p.startDrill(codeDrill)
	if err := os.Remove(filepath.Join(p.docker.Dir(), "image")); err != nil {
		t.Fatal(err)
	}
	before := p.docker.Calls()
	job := p.done("/api/drill/check", map[string]any{"id": codeDrill})
	if !strings.Contains(asText(job["error"]), "is not built") {
		t.Errorf("%v", job)
	}
	if after := strings.TrimPrefix(p.docker.Calls(), before); strings.Contains(after, "build") || strings.Contains(after, "create") {
		t.Errorf("docker was asked to:\n%s", after)
	}
	if p.drill(codeDrill)["ready"] != false {
		t.Error("the page is not told")
	}
}

func TestDrillFilesStayInTheDrill(t *testing.T) {
	p := serve(t)
	if status, _ := p.call("GET", "/api/drill/files?id="+codeDrill, nil); status != http.StatusConflict {
		t.Errorf("files before a start: %d", status)
	}
	p.startDrill(codeDrill)
	dir := p.drillDir(codeDrill)
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	for name, content := range map[string]string{secret: "secret", filepath.Join(dir, "__pycache__", "retry.pyc"): "x", filepath.Join(dir, ".pytest_cache", "v"): "x"} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := p.ok("GET", "/api/drill/files?id="+codeDrill, nil)["files"].([]any)
	if got := asText(files); !strings.Contains(got, "retry.py") || strings.Contains(got, "pycache") || strings.Contains(got, "pytest") {
		t.Errorf("listed %s", got)
	}
	paths := []string{"../secret.txt", "..%5Csecret.txt", "/etc/passwd", "../../drills.json", "a/../../secret.txt", "", "."}
	if os.Symlink(secret, filepath.Join(dir, "link.txt")) == nil {
		paths = append(paths, "link.txt")
	}
	for _, path := range paths {
		status, out := p.call("GET", "/api/drill/file?id="+codeDrill+"&path="+path, nil)
		if status < 400 || strings.Contains(asText(out), "secret\"") {
			t.Errorf("read %q: %d %v", path, status, out)
		}
		status, out = p.call("PUT", "/api/drill/file", map[string]any{"id": codeDrill, "path": path, "content": "overwritten", "force": true})
		// A backslash is refused; %5C is only one in an address.
		if status < 400 && !strings.Contains(path, "%") {
			t.Errorf("wrote %q: %d %v", path, status, out)
		}
	}
	if b, _ := os.ReadFile(secret); string(b) != "secret" {
		t.Errorf("the file outside now holds %q", b)
	}
	for _, id := range []string{"..", "../labs", designDrill, ""} {
		if status, out := p.call("GET", "/api/drill/file?id="+id+"&path=retry.py", nil); status < 400 {
			t.Errorf("drill %q: %d %v", id, status, out)
		}
	}
	// A save does not write over what changed since the file was opened.
	opened := p.ok("GET", "/api/drill/file?id="+codeDrill+"&path=retry.py", nil)
	if err := os.WriteFile(filepath.Join(dir, "retry.py"), []byte("from a terminal"), 0o644); err != nil {
		t.Fatal(err)
	}
	status, out := p.call("PUT", "/api/drill/file", map[string]any{"id": codeDrill, "path": "retry.py", "content": "from the page", "base": opened["hash"]})
	if status != http.StatusConflict || out["changed"] != true {
		t.Errorf("a stale save: %d %v", status, out)
	}
}

func TestADesignIsChangedAndMarkedOnTheServer(t *testing.T) {
	p := serve(t)
	d, err := p.server.drills.Find(designDrill)
	if err != nil {
		t.Fatal(err)
	}
	view := p.drill(designDrill)
	if view["design"] == nil || strings.Contains(asText(view), d.Answer.Why) || strings.Contains(asText(view), "failsAtStart") {
		t.Errorf("the view: %v", view)
	}
	must := func(action string, more map[string]any) map[string]any {
		t.Helper()
		status, out := p.act(action, designDrill, more)
		if status != http.StatusOK {
			t.Fatalf("%s %v: %d %v", action, more, status, out)
		}
		return out
	}
	refused := func(action string, more map[string]any, want int, words string) {
		t.Helper()
		status, out := p.act(action, designDrill, more)
		if status != want || !strings.Contains(asText(out["error"]), words) {
			t.Errorf("%s %v: %d %v", action, more, status, out)
		}
	}
	if judged := must("check", nil); judged["passed"] != false || len(judged["scenarios"].([]any)) != len(d.Design.Scenarios) {
		t.Errorf("as given: %v", judged)
	}
	refused("change", map[string]any{"change": "no-such"}, http.StatusNotFound, "no such change")
	refused("change", map[string]any{"change": "third-database-copy"}, http.StatusConflict, "first make")
	for _, id := range d.Answer.Reference {
		must("change", map[string]any{"change": id})
	}
	refused("change", map[string]any{"change": d.Answer.Reference[0]}, http.StatusConflict, "already made")
	refused("check", nil, http.StatusConflict, "gives up")
	for _, id := range d.Answer.Reference {
		must("explain", map[string]any{"change": id, "because": "money\x1b[2J and\ntime"})
	}
	if choice := p.drill(designDrill)["choices"].([]any)[0].(map[string]any); choice["because"] != "money and time" {
		t.Errorf("the sentence is %q", choice["because"])
	}
	judged := must("check", nil)
	if judged["passed"] != true || len(judged["made"].([]any)) != len(d.Answer.Reference) {
		t.Errorf("the reference: %v", judged)
	}
	if got := p.drill(designDrill)["outcome"]; got != "solved" {
		t.Errorf("the result is %v", got)
	}
	// The terminal reads the same file.
	saved, err := p.server.drills.Choices(designDrill)
	if err != nil || len(saved) != len(d.Answer.Reference) {
		t.Fatalf("%v %v", saved, err)
	}
	must("undo", map[string]any{"change": saved[0].ID})
	left, _ := p.server.drills.Choices(designDrill)
	if slices.ContainsFunc(left, func(c state.Choice) bool { return c.ID == saved[0].ID }) {
		t.Error("the change was not taken back")
	}
	if shown := must("solution", nil); asText(shown["why"]) == "null" {
		t.Errorf("the example after a pass: %v", shown)
	}
	if status, out := p.act("change", codeDrill, map[string]any{"change": "x"}); status != http.StatusConflict {
		t.Errorf("a change to a code drill: %d %v", status, out)
	}
	p.untouched()
}

func TestMemoryTroubleInADrillDoesNotSpeakOfALab(t *testing.T) {
	var all jobs
	j, err := all.start(context.Background(), "check", "", codeDrill, 512, func(context.Context, *job) error {
		return errors.New("cannot allocate memory")
	})
	if err != nil {
		t.Fatal(err)
	}
	all.wait.Wait()
	if p := j.view().Problem; p == nil || !strings.Contains(p.Next, "A drill's container may use 512 MB") {
		t.Errorf("%+v", p)
	}
}
