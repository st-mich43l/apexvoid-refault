package ui

// Nothing that answers a lab may leave the server before internal/practice
// allows it. Every lab is walked through its steps, and at each one every reply
// the page can ask for is searched for what has to wait.

import (
	"io/fs"
	"net/http"
	"strings"
	"testing"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// asText is every string of a reply, keys and values.
func asText(value any) string {
	var all strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			all.WriteString(v + "\n")
		case []any:
			for _, item := range v {
				walk(item)
			}
		case map[string]any:
			for key, item := range v {
				all.WriteString(key + "\n")
				walk(item)
			}
		}
	}
	walk(value)
	return all.String()
}

// secrets is what a lab holds back, by why it is held.
type secrets struct {
	hints                                        []string
	options, feedback, explanations, repair, end []string
}

func secretsOf(t *testing.T, l *lab.Lab) secrets {
	t.Helper()
	s := secrets{hints: l.Hints}
	public, err := l.Text("BRIEF.md")
	if err != nil {
		t.Fatal(err)
	}
	broken := public
	files, err := fs.Sub(refault.Labs, "labs/"+l.ID+"/workspace")
	if err != nil {
		t.Fatal(err)
	}
	err = fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(files, name)
		broken += string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range l.Questions {
		s.explanations = append(s.explanations, q.Explanation)
		for _, o := range q.Options {
			s.options = append(s.options, o.Text)
			s.feedback = append(s.feedback, o.Feedback)
		}
	}
	for _, change := range l.Solution {
		s.repair = append(s.repair, change.Why)
		reference, err := l.ReferenceFile(change.File)
		if err != nil {
			t.Fatal(err)
		}
		// Lines that only the fix has, long enough not to match by chance.
		for _, line := range strings.Split(reference, "\n") {
			if line = strings.TrimSpace(line); len(line) > 30 && !strings.Contains(broken, line) {
				s.repair = append(s.repair, line)
			}
		}
	}
	postmortem, err := l.Text("POSTMORTEM.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(postmortem, "\n") {
		if line = strings.TrimSpace(line); len(line) > 40 && !strings.Contains(public, line) {
			s.end = append(s.end, line)
		}
	}
	return s
}

// everything is all that the page can read without doing anything more.
func (p *page) everything() string {
	p.t.Helper()
	var all strings.Builder
	for _, path := range []string{"/api/state", "/api/lab", "/api/job", "/api/docker", "/api/logs", "/api/files"} {
		all.WriteString(asText(p.ok("GET", path, nil)))
	}
	for _, name := range p.ok("GET", "/api/files", nil)["files"].([]any) {
		if status, out := p.call("GET", "/api/file?path="+name.(string), nil); status == http.StatusOK {
			all.WriteString(asText(out))
		}
	}
	return all.String()
}

func absent(t *testing.T, when, seen string, kinds map[string][]string) {
	t.Helper()
	for kind, list := range kinds {
		for _, secret := range list {
			if len(secret) > 11 && strings.Contains(seen, secret) {
				t.Errorf("%s, the %s %.60q left the server", when, kind, secret)
			}
		}
	}
}

func TestNoAnswerHintReasonOrSolutionLeavesEarly(t *testing.T) {
	p := serve(t)
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	if len(labs) != 20 {
		t.Logf("there are %d labs", len(labs))
	}
	for _, l := range labs {
		t.Run(l.ID, func(t *testing.T) {
			p.t = t
			s := secretsOf(t, l)
			p.start(l.ID)
			all := map[string][]string{"hint": s.hints, "option": s.options, "feedback": s.feedback,
				"explanation": s.explanations, "repair": s.repair, "post-mortem": s.end}
			absent(t, "after a start", p.everything(), all)

			// Asking for what is still locked is refused, and says nothing.
			var cause, prevention, value lab.Question
			for _, q := range l.Questions {
				switch {
				case q.Stage == lab.StageCause:
					cause = q
				case q.Stage == lab.StagePrevention:
					prevention = q
				case value.ID == "":
					value = q
				}
			}
			right, wrong := pick(cause, true), pick(cause, false)
			for _, ask := range []struct {
				path string
				body any
			}{
				{"/api/answer", map[string]any{"id": cause.ID, "value": right.ID}},
				{"/api/reveal", map[string]any{"id": cause.ID}},
				{"/api/reveal", map[string]any{"id": prevention.ID}},
				{"/api/hint", map[string]any{}},
				{"/api/solution", map[string]any{}},
			} {
				status, out := p.call("POST", ask.path, ask.body)
				if status != http.StatusConflict {
					t.Errorf("%s %v: got %d", ask.path, ask.body, status)
				}
				absent(t, "refusing "+ask.path, asText(out), all)
			}

			// A prediction opens the options, and nothing else.
			p.ok("POST", "/api/predict", map[string]any{"text": "something is wrong"})
			delete(all, "option")
			seen := p.everything()
			absent(t, "after a prediction", seen, all)
			if !strings.Contains(seen, right.Text) {
				t.Errorf("the options did not open")
			}

			// One hint, and only that one.
			p.ok("POST", "/api/hint", map[string]any{})
			all["hint"] = s.hints[1:]
			seen = p.everything()
			absent(t, "after one hint", seen, all)
			if !strings.Contains(seen, s.hints[0]) {
				t.Errorf("the hint taken is missing")
			}

			// A wrong choice gets its own feedback and no other.
			out := p.ok("POST", "/api/answer", map[string]any{"id": cause.ID, "value": wrong.ID})
			if out["correct"] != false || out["explanation"] != "" || out["feedback"] != wrong.Feedback {
				t.Errorf("a wrong answer got %v", out)
			}
			all["feedback"] = without(s.feedback, wrong.Feedback)
			absent(t, "after a wrong answer", asText(out)+p.everything(), all)

			// A right one gets its own explanation and no other.
			p.ok("POST", "/api/answer", map[string]any{"id": cause.ID, "value": right.ID})
			all["explanation"] = without(s.explanations, cause.Explanation)
			seen = p.everything()
			absent(t, "after a right answer", seen, all)
			if !strings.Contains(seen, cause.Explanation) {
				t.Errorf("the explanation of the answer is missing")
			}

			// The reference leaves once the learner confirms.
			out = p.ok("POST", "/api/solution", map[string]any{"confirm": true})
			for _, why := range l.Solution {
				if !strings.Contains(asText(out), why.Why) {
					t.Errorf("the reason for %s is missing", why.File)
				}
			}
		})
	}
}

func pick(q lab.Question, correct bool) lab.Option {
	for _, o := range q.Options {
		if o.Correct == correct {
			return o
		}
	}
	return lab.Option{}
}

func without(list []string, one string) []string {
	var rest []string
	for _, item := range list {
		if item != one {
			rest = append(rest, item)
		}
	}
	return rest
}
