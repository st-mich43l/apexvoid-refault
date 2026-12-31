package practice

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

var ctx = context.Background()

func theLab(t *testing.T, id string) *lab.Lab {
	t.Helper()
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range labs {
		if l.ID == id {
			return l
		}
	}
	t.Fatalf("no lab %s", id)
	return nil
}

// system stands in for the running lab: what each probe would print now.
type system struct {
	version, size string
	err           error
	calls         int
}

func (s *system) probe(_ context.Context, service, script string) (string, error) {
	s.calls++
	if service != "backup" {
		return "", errors.New("unexpected service " + service)
	}
	if s.err != nil {
		return "", s.err
	}
	if strings.Contains(script, "pg_dump --version") {
		return s.version + "\n", nil
	}
	return s.size + "\n", nil
}

func broken() *system { return &system{version: "15", size: "0"} }

func session(t *testing.T, s *system) Session {
	return Session{Lab: theLab(t, "backups-that-never-ran"), Progress: &state.Progress{}, Probe: s.probe}
}

func answer(t *testing.T, s Session, id, value string) Mark {
	t.Helper()
	mark, err := s.Answer(ctx, id, value)
	if err != nil {
		t.Fatalf("answer %s %q: %v", id, value, err)
	}
	return mark
}

func TestCauseAndPreventionStayLockedUntilAPredictionOrAPass(t *testing.T) {
	unlockers := map[string]func(Session){
		"prediction": func(s Session) { _ = s.Predict("the client is old") },
		"pass":       func(s Session) { s.RecordPass(time.Now()) },
	}
	for name, unlock := range unlockers {
		s := session(t, broken())
		for _, q := range s.Questions() {
			wantLocked := q.Stage != lab.StageEvidence
			if q.Locked != wantLocked {
				t.Errorf("%s: %s locked=%v, want %v", name, q.ID, q.Locked, wantLocked)
			}
			if q.Locked && len(q.Options) > 0 {
				t.Errorf("%s: locked question %s shows its options", name, q.ID)
			}
		}
		if _, err := s.Answer(ctx, "cause", "version"); !errors.Is(err, ErrLocked) {
			t.Errorf("answering a locked question: %v", err)
		}
		if _, err := s.Reveal(ctx, "prevention"); !errors.Is(err, ErrLocked) {
			t.Errorf("revealing a locked question: %v", err)
		}
		if len(s.Progress.Answers) != 0 {
			t.Error("a refused answer was recorded")
		}
		unlock(s)
		for _, q := range s.Questions() {
			if q.Locked {
				t.Errorf("%s: %s is still locked", name, q.ID)
			}
		}
	}
}

func TestWrongThenRight(t *testing.T) {
	s := session(t, broken())
	_ = s.Predict("a guess")

	mark := answer(t, s, "cause", "password")
	if mark.Correct || mark.Explanation != "" || !strings.Contains(mark.Feedback, "psql") {
		t.Fatalf("wrong choice: %+v", mark)
	}
	mark = answer(t, s, "cause", " VERSION ")
	if !mark.Correct || mark.Explanation == "" || mark.Feedback != "" {
		t.Fatalf("right choice: %+v", mark)
	}
	if a := s.Progress.Answers["cause"]; !a.Solved || a.Revealed || a.Attempts != 2 {
		t.Fatalf("recorded %+v", a)
	}
	// Trying another option afterwards does not take the answer back.
	answer(t, s, "cause", "disk")
	if a := s.Progress.Answers["cause"]; !a.Solved || a.Attempts != 2 {
		t.Fatalf("recorded %+v", a)
	}

	if mark := answer(t, s, "pg-dump-version", "17"); mark.Correct || mark.Feedback != "" {
		t.Fatalf("wrong value: %+v", mark)
	}
	if mark := answer(t, s, "pg-dump-version", " 15.0 "); !mark.Correct {
		t.Fatal("numbers are compared as numbers")
	}

	if _, err := s.Answer(ctx, "cause", "gremlins"); !errors.Is(err, ErrNotAnOption) {
		t.Errorf("unknown option: %v", err)
	}
	if _, err := s.Answer(ctx, "dump-size", "  "); !errors.Is(err, ErrEmpty) {
		t.Errorf("empty answer: %v", err)
	}
	if _, err := s.Answer(ctx, "nothing", "1"); !errors.Is(err, ErrUnknownQuestion) {
		t.Errorf("unknown question: %v", err)
	}
}

func TestAcceptListIgnoresCaseAndSpace(t *testing.T) {
	s := Session{Lab: theLab(t, "small-transactions-empty-pool"), Progress: &state.Progress{}}
	if !answer(t, s, "connection-state", "  Idle In Transaction ").Correct {
		t.Error("case and space must not matter")
	}
	if answer(t, s, "pool-size", "05.0").Correct != true {
		t.Error("05.0 is the number 5")
	}
	if answer(t, s, "pool-size", "10").Correct {
		t.Error("10 is not 5")
	}
}

func TestAProbeFailureIsNeverAWrongAnswer(t *testing.T) {
	for name, s := range map[string]*system{
		"script failed": {err: errors.New("service is not running")},
		"printed none":  {version: "15", size: ""},
		"printed two":   {version: "15", size: "0\n1"},
	} {
		sess := session(t, s)
		var probe *ProbeError
		if _, err := sess.Answer(ctx, "dump-size", "0"); !errors.As(err, &probe) {
			t.Errorf("%s: got %v, want a ProbeError", name, err)
		}
		if _, err := sess.Reveal(ctx, "dump-size"); !errors.As(err, &probe) {
			t.Errorf("%s: reveal got %v", name, err)
		}
		if len(sess.Progress.Answers) != 0 || len(sess.Progress.Expected) != 0 {
			t.Errorf("%s: something was recorded: %+v", name, sess.Progress)
		}
	}
}

func TestExpectedValuesSurviveTheFix(t *testing.T) {
	live := broken()
	s := session(t, live)
	// The first attempt saves the value, right or wrong.
	answer(t, s, "dump-size", "999")
	// Capture, as `check` does, saves the rest and keeps what is saved.
	if err := s.Capture(ctx); err != nil {
		t.Fatal(err)
	}
	if s.PendingProbes() {
		t.Fatal("values are still pending")
	}

	live.version, live.size = "17", "48213" // The learner fixes the system.
	calls := live.calls
	if !answer(t, s, "dump-size", "0").Correct || !answer(t, s, "pg-dump-version", "15").Correct {
		t.Fatal("what was true before the fix must still be accepted")
	}
	if live.calls != calls {
		t.Fatal("a saved value was probed again")
	}
}

func TestOutcomes(t *testing.T) {
	cases := []struct {
		name string
		do   func(Session)
		want string
	}{
		{"nothing", func(Session) {}, Solved},
		{"a wrong answer is free", func(s Session) { answer(t, s, "dump-size", "7") }, Solved},
		{"a hint", func(s Session) { _ = s.Predict("x"); _, _, _ = s.NextHint() }, SolvedWithHints},
		{"a revealed answer", func(s Session) { _, _ = s.Reveal(ctx, "dump-size") }, SolvedAfterAnswer},
		{"the solution", func(s Session) { s.ShowSolution() }, SolvedAfterAnswer},
		{"a hint and the solution", func(s Session) { _ = s.Predict("x"); _, _, _ = s.NextHint(); s.ShowSolution() }, SolvedAfterAnswer},
		{"revealing what was already solved", func(s Session) {
			answer(t, s, "dump-size", "0")
			_, _ = s.Reveal(ctx, "dump-size")
		}, Solved},
	}
	for _, c := range cases {
		s := session(t, broken())
		c.do(s)
		first := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
		s.RecordPass(first)
		if s.Progress.Outcome != c.want {
			t.Errorf("%s: outcome %q, want %q", c.name, s.Progress.Outcome, c.want)
		}
		// Help taken after the pass changes nothing.
		s.ShowSolution()
		_, _ = s.Reveal(ctx, "cause")
		s.RecordPass(first.Add(time.Hour))
		if s.Progress.Outcome != c.want || !s.Progress.PassedAt.Equal(first) {
			t.Errorf("%s: the record changed to %q at %s", c.name, s.Progress.Outcome, s.Progress.PassedAt)
		}
	}
}

func TestHintsNeedAPrediction(t *testing.T) {
	s := session(t, broken())
	if _, _, err := s.NextHint(); !errors.Is(err, ErrNeedsPrediction) {
		t.Fatalf("got %v", err)
	}
	_ = s.Predict("x")
	for n := 1; n <= len(s.Lab.Hints); n++ {
		hint, ok, err := s.NextHint()
		if err != nil || !ok || hint.Number != n {
			t.Fatalf("hint %d: %+v %v %v", n, hint, ok, err)
		}
	}
	if _, ok, _ := s.NextHint(); ok || s.Progress.HintsUsed != len(s.Lab.Hints) {
		t.Fatal("hints ran past the end")
	}
}

func TestSteps(t *testing.T) {
	s := session(t, broken())
	done := func() (got string) {
		for _, step := range s.Steps() {
			if step.Done {
				got += step.Name + " "
			}
		}
		return strings.TrimSpace(got)
	}
	if got := done(); got != "" {
		t.Fatalf("done at the start: %q", got)
	}
	answer(t, s, "dump-size", "0")
	_, _ = s.Reveal(ctx, "pg-dump-version")
	if got := done(); got != "Investigate" {
		t.Fatalf("done: %q", got)
	}
	_ = s.Predict("x")
	answer(t, s, "cause", "version")
	s.RecordPass(time.Now())
	answer(t, s, "prevention", "job-error") // Wrong: not done.
	if got := done(); got != "Investigate Predict Diagnose Fix" {
		t.Fatalf("done: %q", got)
	}
	answer(t, s, "prevention", "fresh-backup")
	s.ShowSolution()
	if got := done(); got != "Investigate Predict Diagnose Fix Prevent Compare" {
		t.Fatalf("done: %q", got)
	}
}

func TestCompare(t *testing.T) {
	s := session(t, broken())
	dir := filepath.Join(t.TempDir(), "work")
	if err := s.Lab.Unpack(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "backup", "check_backup.sh")); err != nil {
		t.Fatal(err)
	}
	files, err := s.Compare(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("got %d files", len(files))
	}
	for _, f := range files {
		if f.Why == "" || f.Reference == "" || f.Missing != (f.Name == "backup/check_backup.sh") {
			t.Errorf("%+v", f)
		}
	}
}

// A link in the workspace must not let a comparison read outside it.
func TestCompareRefusesALinkOutOfTheWorkspace(t *testing.T) {
	s := session(t, broken())
	dir := filepath.Join(t.TempDir(), "work")
	if err := s.Lab.Unpack(dir); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "backup", "backup.sh")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, link); err != nil {
		t.Skip("cannot make links here:", err)
	}
	if files, err := s.Compare(dir); err == nil {
		t.Fatalf("read through the link: %+v", files)
	}
}

func TestVerifyCatchesAProbeThatPrintsNothing(t *testing.T) {
	l := theLab(t, "backups-that-never-ran")
	dir := filepath.Join(t.TempDir(), "work")
	if err := l.Unpack(dir); err != nil {
		t.Fatal(err)
	}
	probed, err := Verify(ctx, l, broken().probe, dir)
	if err != nil || len(probed) != 2 {
		t.Fatalf("%v %v", probed, err)
	}
	if _, err := Verify(ctx, l, (&system{version: "15"}).probe, dir); err == nil {
		t.Fatal("an empty probe passed")
	}
	// A workspace that already is the reference has nothing to compare.
	if err := l.ApplySolution(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(ctx, l, broken().probe, dir); err == nil || !strings.Contains(err.Error(), "does not differ") {
		t.Fatalf("got %v", err)
	}
}

// state.json written before questions existed.
func TestOldStateStillLoads(t *testing.T) {
	home := t.TempDir()
	old := `{"active":"backups-that-never-ran","labs":{"backups-that-never-ran":
		{"startedAt":"2026-12-28T01:00:00Z","prediction":"disk","hintsUsed":2,"passedAt":"2026-12-28T02:00:00Z"}}}`
	if err := os.WriteFile(filepath.Join(home, "state.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := state.Load(home)
	if err != nil {
		t.Fatal(err)
	}
	p := st.Labs[st.Active]
	s := Session{Lab: theLab(t, st.Active), Progress: p, Probe: broken().probe}
	if !s.Passed() || !s.Unlocked() || p.HintsUsed != 2 || p.Outcome != "" {
		t.Fatalf("loaded %+v", p)
	}
	s.RecordPass(time.Now()) // It passed before: no outcome is invented.
	if p.Outcome != "" {
		t.Fatalf("outcome %q", p.Outcome)
	}
	answer(t, s, "dump-size", "0")
	// Saving keeps the old file readable and adds to it.
	if _, err := state.Update(home, func(latest *state.State) error {
		latest.Labs[st.Active] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var saved struct{ Labs map[string]*state.Progress }
	raw, err := os.ReadFile(filepath.Join(home, "state.json"))
	if err != nil || json.Unmarshal(raw, &saved) != nil {
		t.Fatal(err)
	}
	if got := saved.Labs[st.Active]; got.Expected["dump-size"] != "0" || !got.Answers["dump-size"].Solved {
		t.Fatalf("saved %+v", got)
	}
}
