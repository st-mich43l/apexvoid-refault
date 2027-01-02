package ui

// Everything about a lab that leaves the server is chosen here, field by field.
// A question's options wait for a prediction, and its answer and explanation
// until the learner has found or been shown them, as internal/practice says. A
// hint leaves once it is taken. The reference fix leaves only through solution.

import (
	"fmt"
	"slices"
	"strings"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

type summary struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	Track    string `json:"track"`
	Level    string `json:"level"`
	Minutes  int    `json:"minutes"`
	Memory   int    `json:"memory"`
	Elevated bool   `json:"elevated"`
	Progress string `json:"progress"`
	Passed   bool   `json:"passed"`
}

func summarise(l *lab.Lab, p *state.Progress) summary {
	s := summary{ID: l.ID, Title: l.Title, Summary: l.Summary, Track: l.Track, Level: l.Level,
		Minutes: l.Minutes, Memory: l.Memory, Elevated: l.Elevated}
	s.Progress, s.Passed = described(p)
	return s
}

// described says how far the learner is with a lab or a drill.
func described(p *state.Progress) (text string, passed bool) {
	switch {
	case p == nil:
		return "not started", false
	case p.PassedAt == nil:
		return "in progress", false
	}
	outcome := p.Outcome
	if outcome == "" { // Passed before outcomes were recorded.
		outcome = "passed"
	}
	return fmt.Sprintf("%s on %s, hints used: %d", outcome, p.PassedAt.Format("2006-01-02"), p.HintsUsed), true
}

type option struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type question struct {
	ID          string   `json:"id"`
	Stage       string   `json:"stage"`
	Type        string   `json:"type"`
	Prompt      string   `json:"prompt"`
	Options     []option `json:"options,omitempty"`
	Locked      bool     `json:"locked"`
	Solved      bool     `json:"solved"`
	Revealed    bool     `json:"revealed"`
	Tried       bool     `json:"tried"`
	Answer      string   `json:"answer,omitempty"`      // Once found or shown.
	Explanation string   `json:"explanation,omitempty"` // Once found or shown.
}

func questions(s practice.Session) []question {
	list := []question{}
	for i, q := range s.Questions() {
		view := question{ID: q.ID, Stage: q.Stage, Type: q.Type, Prompt: q.Prompt, Locked: q.Locked, Solved: q.Solved, Revealed: q.Revealed}
		for _, o := range q.Options {
			view.Options = append(view.Options, option{o.ID, o.Text})
		}
		if a := s.Progress.Answers[q.ID]; a != nil {
			view.Tried = a.Attempts > 0
		}
		if q.Solved || q.Revealed {
			full := s.Lab.Questions[i] // Questions keeps the order of the lab.
			view.Explanation = full.Explanation
			view.Answer = answerOf(full, s.Progress)
		}
		list = append(list, view)
	}
	return list
}

func answerOf(q lab.Question, p *state.Progress) string {
	if q.Type == lab.TypeChoice {
		i := slices.IndexFunc(q.Options, func(o lab.Option) bool { return o.Correct })
		return q.Options[i].Text
	}
	if q.Probe != nil {
		return p.Expected[q.ID]
	}
	return strings.Join(q.Accept, " or ")
}

type step struct {
	Name   string `json:"name"`
	Done   bool   `json:"done"`
	Detail string `json:"detail"`
}

type check struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Passed bool   `json:"passed"`
	Output string `json:"output,omitempty"`
}

type checked struct {
	Results []check `json:"results"`
	Failed  int     `json:"failed"`
}

type labView struct {
	summary
	Brief         string     `json:"brief"`
	Workspace     string     `json:"workspace"`
	Shell         string     `json:"shell"`
	Services      []string   `json:"services"`
	Running       []string   `json:"running"`
	Checks        []check    `json:"checks"` // Their titles. LastCheck has the results.
	LastCheck     *checked   `json:"lastCheck"`
	Steps         []step     `json:"steps"`
	Prediction    string     `json:"prediction"`
	Questions     []question `json:"questions"`
	Hints         []string   `json:"hints"` // The ones taken.
	HintsTotal    int        `json:"hintsTotal"`
	Outcome       string     `json:"outcome"`
	SolutionShown bool       `json:"solutionShown"`
}

func view(s practice.Session) labView {
	l, p := s.Lab, s.Progress
	v := labView{
		summary: summarise(l, p), Shell: l.Shell, Prediction: p.Prediction, Questions: questions(s),
		Hints: l.Hints[:min(p.HintsUsed, len(l.Hints))], HintsTotal: len(l.Hints),
		Outcome: p.Outcome, SolutionShown: p.SolutionShown,
		Services: []string{}, Running: []string{}, Checks: []check{},
	}
	for _, c := range l.Checks {
		v.Checks = append(v.Checks, check{ID: c.ID, Title: c.Title})
	}
	for _, one := range s.Steps() {
		v.Steps = append(v.Steps, step{one.Name, one.Done, one.Detail})
	}
	return v
}
