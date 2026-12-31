package interview

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// Ratings a candidate, or a friend, can give against the written examples.
const (
	NotYet = "not yet"
	Good   = "good"
	Strong = "strong"
)

var (
	ErrFinished    = errors.New("this interview is finished")
	ErrPaused      = errors.New("the interview is paused")
	ErrTimeOver    = errors.New("the time is over")
	ErrEmpty       = errors.New("the answer is empty")
	ErrAnswered    = errors.New("this question is already answered, and an answer cannot be changed")
	ErrNotAnswered = errors.New("answer the question first")
	ErrNoQuestions = errors.New("there are no more questions")
	ErrRating      = errors.New("a rating is not yet, good or strong")
	ErrNothing     = errors.New("there is no material for this yet")
)

// Candidate is a lab that has material for the level and round asked for.
type Candidate struct {
	Lab    string
	Passed bool
}

// Choose picks the lab of a surprise interview: one that has not been passed, if
// there is such a lab, and not the one used last time, if there is another.
// seen is true when every candidate had been passed already.
func Choose(candidates []Candidate, previous string, pick func(n int) int) (lab string, seen bool, err error) {
	var open []string
	for _, c := range candidates {
		if !c.Passed {
			open = append(open, c.Lab)
		}
	}
	if len(open) == 0 {
		seen = true
		for _, c := range candidates {
			open = append(open, c.Lab)
		}
	}
	if len(open) == 0 {
		return "", false, ErrNothing
	}
	if len(open) > 1 {
		open = slices.DeleteFunc(open, func(id string) bool { return id == previous })
	}
	return open[pick(len(open))], seen, nil
}

// Answer is what the candidate said to one question.
type Answer struct {
	Text      string   `json:"text"`
	FollowUps []string `json:"followUps,omitempty"`
	Rating    string   `json:"rating,omitempty"`
	Late      bool     `json:"late,omitempty"` // Given after the time had ended.
}

// CheckResult is one lab check as it came out.
type CheckResult struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Passed bool   `json:"passed"`
}

// CheckRun is the last time the checks ran.
type CheckRun struct {
	At      time.Duration `json:"at"` // How far into the interview it started.
	Results []CheckResult `json:"results"`
}

// Passed returns how many checks passed.
func (c *CheckRun) Passed() (n int) {
	for _, r := range c.Results {
		if r.Passed {
			n++
		}
	}
	return n
}

// Record is one interview, as it is saved.
type Record struct {
	ID       int                `json:"id"`
	Level    string             `json:"level"`
	Round    string             `json:"round"`
	Lab      string             `json:"lab"`
	Role     string             `json:"role,omitempty"` // The role path it was drawn from.
	Seen     bool               `json:"seen,omitempty"` // Every lab had been passed, so this one was known.
	Started  time.Time          `json:"started"`
	Finished *time.Time         `json:"finished,omitempty"`
	Clock    Clock              `json:"clock"`
	Order    []string           `json:"order"` // Question ids, fixed at the start.
	Next     int                `json:"next"`  // The question being asked, as an index into Order.
	Answers  map[string]*Answer `json:"answers,omitempty"`
	Hints    int                `json:"hints,omitempty"`
	Pauses   int                `json:"pauses,omitempty"`
	Checks   *CheckRun          `json:"checks,omitempty"`
}

// New starts an interview. The clock runs from now.
func New(id int, level Level, round Round, lab string, seen bool, set *Set, now Reading) *Record {
	r := &Record{ID: id, Level: level.ID, Round: round.ID, Lab: lab, Seen: seen, Started: now.Wall,
		Clock: startClock(time.Duration(round.Minutes)*time.Minute, now)}
	for _, q := range set.Usable() {
		r.Order = append(r.Order, q.ID)
	}
	return r
}

// Advance brings the clock up to date. Call it before looking at the time.
func (r *Record) Advance(now Reading) { r.Clock.tick(now) }

// Allowed says whether the candidate may work on the interview now.
func (r *Record) Allowed() error {
	switch {
	case r.Finished != nil:
		return ErrFinished
	case r.Clock.Over():
		return ErrTimeOver
	case !r.Clock.Running:
		return ErrPaused
	}
	return nil
}

// Pause stops the clock.
func (r *Record) Pause(now Reading) error {
	r.Advance(now)
	if err := r.Allowed(); err != nil {
		return err
	}
	r.Clock.Running = false
	r.Pauses++
	return nil
}

// Resume starts the clock again. After the time has ended, the candidate has to
// ask to carry on without it.
func (r *Record) Resume(now Reading, untimed bool) error {
	r.Advance(now)
	if r.Finished != nil {
		return ErrFinished
	}
	if r.Clock.Over() && !untimed {
		return ErrTimeOver
	}
	r.Clock.Untimed = r.Clock.Untimed || (untimed && r.Clock.Over())
	r.Clock.Running = true
	return nil
}

// Finish closes the interview. Nothing about it changes afterwards.
func (r *Record) Finish(now Reading) error {
	if r.Finished != nil {
		return ErrFinished
	}
	r.Advance(now)
	r.Clock.Running = false
	r.Finished = &now.Wall
	return nil
}

// Current returns the question being asked, its number and how many there are.
func (r *Record) Current(set *Set) (q Question, number, total int, ok bool) {
	total = len(r.Order)
	if r.Next >= total {
		return Question{}, total, total, false
	}
	for _, q := range set.Questions {
		if q.ID == r.Order[r.Next] {
			return q, r.Next + 1, total, true
		}
	}
	return Question{}, total, total, false
}

// Answered reports whether the current question has its answer.
func (r *Record) Answered(id string) bool { return r.Answers[id] != nil }

// Answer saves the answer to the current question. An answer typed while the
// time ran out is kept and marked, never thrown away.
func (r *Record) Answer(now Reading, set *Set, text string, followUps []string) error {
	r.Advance(now)
	if r.Finished != nil {
		return ErrFinished
	}
	q, _, _, ok := r.Current(set)
	switch {
	case !ok:
		return ErrNoQuestions
	case r.Answered(q.ID):
		return ErrAnswered
	case strings.TrimSpace(text) == "":
		return ErrEmpty
	}
	if r.Answers == nil {
		r.Answers = map[string]*Answer{}
	}
	r.Answers[q.ID] = &Answer{Text: strings.TrimSpace(text), FollowUps: followUps, Late: r.Clock.Over()}
	return nil
}

// Examples returns the written examples for the current question, only once it
// has been answered.
func (r *Record) Examples(set *Set) (Question, error) {
	q, _, _, ok := r.Current(set)
	if !ok {
		return Question{}, ErrNoQuestions
	}
	if !r.Answered(q.ID) {
		return Question{}, ErrNotAnswered
	}
	return q, nil
}

// Rate saves the rating of the current answer, or none when it is empty, and
// moves to the next question.
func (r *Record) Rate(set *Set, rating string) error {
	if r.Finished != nil {
		return ErrFinished
	}
	q, err := r.Examples(set)
	if err != nil {
		return err
	}
	rating = strings.ToLower(strings.TrimSpace(rating))
	if rating != "" && rating != NotYet && rating != Good && rating != Strong {
		return ErrRating
	}
	r.Answers[q.ID].Rating = rating
	r.Next++
	return nil
}

// Runs reports whether this interview has a system to work on.
func (r *Record) Runs() bool {
	round, _ := FindRound(r.Round)
	return round.Runs
}

// Hint returns the next hint of the lab and records that it was given. A round
// that runs nothing has none.
func (r *Record) Hint(hints []string) (number int, text string, ok bool) {
	if !r.Runs() || r.Hints >= len(hints) {
		return 0, "", false
	}
	r.Hints++
	return r.Hints, hints[r.Hints-1], true
}

// Record keeps the results of a run of the checks that started at the given
// point of the interview.
func (r *Record) Record(at time.Duration, results []CheckResult) error {
	if r.Finished != nil {
		return ErrFinished
	}
	r.Checks = &CheckRun{At: at, Results: results}
	return nil
}

// Passed reports that the last run of the checks passed every one.
func (r *Record) Passed() bool {
	return r.Checks != nil && len(r.Checks.Results) > 0 && r.Checks.Passed() == len(r.Checks.Results)
}

// Row is one skill in the report: what was rated, and what would be better.
type Row struct {
	Skill, Prompt, Answer, Rating string
	Answered, Late                bool
	// NextMark and NextStep describe the mark above the one given. They are empty
	// for a strong answer, for one that was not rated and for no answer at all.
	NextMark, NextStep string
}

// Report is what an interview came to. The checks are measured; the ratings are
// the candidate's own. The two are never added up.
type Report struct {
	Rows  []Row
	Story *Story // Only when every check passed: it gives the answer away.
}

// Report builds the report of a finished interview from what was asked and,
// where there is a lab, the outline of its story.
func (r *Record) Report(set *Set, story *Story) (Report, error) {
	if r.Finished == nil {
		return Report{}, errors.New("the report comes after the interview: finish it first")
	}
	if set == nil {
		return Report{}, ErrNothing
	}
	var report Report
	for _, id := range r.Order {
		i := slices.IndexFunc(set.Questions, func(q Question) bool { return q.ID == id })
		if i < 0 {
			continue
		}
		q := set.Questions[i]
		row := Row{Skill: q.Skill, Prompt: q.Prompt}
		if a := r.Answers[id]; a != nil {
			row.Answered, row.Answer, row.Rating, row.Late = true, a.Text, a.Rating, a.Late
			switch a.Rating {
			case NotYet:
				row.NextMark, row.NextStep = Good, q.Examples.Good
			case Good:
				row.NextMark, row.NextStep = Strong, q.Examples.Strong
			}
		}
		report.Rows = append(report.Rows, row)
	}
	// The outline gives the answer away, so it waits for a pass. An incident
	// story is only ever about a lab that is finished already.
	if story != nil && (r.Passed() || r.Round == "incident-story") {
		copied := *story
		report.Story = &copied
	}
	return report, nil
}
