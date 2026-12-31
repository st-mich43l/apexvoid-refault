// Package record keeps what a broken lab showed, so that the website can put
// the same evidence in front of a learner who has nothing installed. The
// commands of a lab are in case/case.json, their output in case/recording.json,
// and only a run of the lab writes the second.
package record

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// Case lists what a learner may look at.
type Case struct {
	// How long the lab runs before it is recorded, so that there is a history
	// to read.
	SettleSeconds int    `json:"settleSeconds"`
	Items         []Item `json:"items"`
}

// Item is one command. It runs either inside a service or through Compose.
type Item struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"` // Says what it is, never why it matters.
	Service string   `json:"service,omitempty"`
	Run     string   `json:"run,omitempty"`
	Compose []string `json:"compose,omitempty"`
	Tail    int      `json:"tail,omitempty"`  // Keep only the last lines.
	Holds   []string `json:"holds,omitempty"` // Facts: patterns the output must match.
}

// Command is what the learner is shown.
func (i Item) Command() string {
	if i.Service != "" {
		return i.Run
	}
	return "docker compose " + strings.Join(i.Compose, " ")
}

func (i Item) args() []string {
	if i.Service != "" {
		return []string{"exec", "-T", i.Service, "sh", "-c", i.Run}
	}
	return i.Compose
}

type Recording struct {
	RecordedAt time.Time `json:"recordedAt"`
	// The accepted value of every question that is measured in the running lab.
	Expected map[string]string `json:"expected"`
	Items    []Output          `json:"items"`
}

type Output struct {
	ID      string `json:"id"`
	Service string `json:"service,omitempty"`
	Command string `json:"command"`
	LeftOut int    `json:"leftOut,omitempty"` // Earlier lines that are not kept.
	Output  string `json:"output"`
}

// Load reads the case of a lab, or returns nothing when the lab has none.
func Load(l *lab.Lab) (*Case, error) {
	text, err := l.Text("case/case.json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var c Case
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return nil, fmt.Errorf("case.json: %w", err)
	}
	return &c, c.validate()
}

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (c *Case) validate() error {
	seen := map[string]bool{}
	for _, i := range c.Items {
		switch {
		case !validID.MatchString(i.ID) || seen[i.ID] || i.Name == "":
			return fmt.Errorf("item %q needs a name and a unique id of a-z, 0-9 and hyphens", i.ID)
		case (i.Service != "" && i.Run != "") == (len(i.Compose) > 0):
			return fmt.Errorf("item %s needs either service and run, or compose", i.ID)
		}
		seen[i.ID] = true
		for _, pattern := range i.Holds {
			if _, err := regexp.Compile(pattern); err != nil {
				return fmt.Errorf("item %s: %w", i.ID, err)
			}
		}
	}
	if len(c.Items) == 0 {
		return errors.New("a case needs items to look at")
	}
	return nil
}

// Verify says why a recording does not belong to a case: a command that was not
// recorded as listed, a fact that is not in the output, or a missing value.
func Verify(l *lab.Lab, c *Case, r Recording) error {
	var problems []error
	report := func(format string, a ...any) { problems = append(problems, fmt.Errorf(format, a...)) }
	if len(r.Items) != len(c.Items) {
		report("%d commands are listed and %d are recorded", len(c.Items), len(r.Items))
	}
	for n, item := range c.Items {
		if n >= len(r.Items) {
			break
		}
		got := r.Items[n]
		if got.ID != item.ID || got.Command != item.Command() || got.Service != item.Service {
			report("item %s: the recording is of another command, %q", item.ID, got.Command)
			continue
		}
		for _, pattern := range item.Holds {
			if !regexp.MustCompile(pattern).MatchString(got.Output) {
				report("item %s: the output no longer matches %q:\n%s", item.ID, pattern, got.Output)
			}
		}
	}
	probed := map[string]bool{}
	for _, q := range l.Questions {
		if q.Probe != nil {
			probed[q.ID] = true
			if r.Expected[q.ID] == "" {
				report("question %s: no value was recorded", q.ID)
			}
		}
	}
	for id := range maps.Keys(r.Expected) {
		if !probed[id] {
			report("a value is recorded for %q, which is not measured", id)
		}
	}
	return errors.Join(problems...)
}

// Project is the running lab.
type Project interface {
	Probe(ctx context.Context, service, script string) (string, error)
	// Output runs a Compose command and returns what it printed. A command that
	// exits with an error is an error.
	Output(ctx context.Context, args ...string) (string, error)
}

// Take runs every command of a case against the running lab. The measured
// values are read the way the command line reads them.
func Take(ctx context.Context, l *lab.Lab, c *Case, p Project, now func() time.Time) (Recording, error) {
	progress := &state.Progress{}
	session := practice.Session{Lab: l, Progress: progress, Probe: p.Probe}
	if err := session.Capture(ctx); err != nil {
		return Recording{}, err
	}
	r := Recording{RecordedAt: now().UTC().Truncate(time.Second), Expected: progress.Expected}
	for _, item := range c.Items {
		out, err := p.Output(ctx, item.args()...)
		if err != nil {
			return Recording{}, fmt.Errorf("item %s: %w", item.ID, err)
		}
		output := Output{ID: item.ID, Service: item.Service, Command: item.Command()}
		output.Output, output.LeftOut = shorten(out, item.Tail)
		r.Items = append(r.Items, output)
	}
	return r, nil
}

// shorten keeps the last lines and counts the ones it drops.
func shorten(out string, tail int) (string, int) {
	out = strings.TrimRight(strings.ReplaceAll(out, "\r\n", "\n"), " \n")
	lines := strings.Split(out, "\n")
	if tail <= 0 || len(lines) <= tail {
		return out, 0
	}
	return strings.Join(lines[len(lines)-tail:], "\n"), len(lines) - tail
}
