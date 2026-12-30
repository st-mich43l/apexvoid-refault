package cli

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// desk runs interview commands with a clock and a choice the test controls.
type desk struct {
	t     *testing.T
	home  string
	past  time.Duration // How far the clock has moved.
	pick  int
	seen  strings.Builder // Everything printed.
	check string          // Exit status of the fake checks.
}

func newDesk(t *testing.T) *desk {
	t.Helper()
	d := &desk{t: t, check: "0"}
	d.home = fakeDocker(t, "0")
	bin := filepath.SplitList(os.Getenv("PATH"))[0]
	// Records every call, and fails checks when the file "fail" exists.
	script := "#!/bin/sh\necho \"$*\" >> " + bin + "/calls\ncase \" $* \" in *' exec '*) echo output; [ -f " + bin + "/fail ] && exit 1;; esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

func (d *desk) failChecks(fail bool) {
	marker := filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "fail")
	if fail {
		if err := os.WriteFile(marker, nil, 0o600); err != nil {
			d.t.Fatal(err)
		}
		return
	}
	_ = os.Remove(marker)
}

func (d *desk) run(input string, args ...string) (string, error) {
	var out bytes.Buffer
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	app := &App{In: strings.NewReader(input), Out: &out, Version: "test",
		clock: func() interview.Reading {
			return interview.Reading{Wall: start.Add(d.past), Uptime: time.Hour + d.past, Boot: "a"}
		},
		pick: func(n int) int { return d.pick % n }}
	err := app.Run(context.Background(), append([]string{"interview"}, args...))
	d.seen.WriteString(out.String())
	if err != nil {
		d.seen.WriteString(err.Error())
	}
	return out.String(), err
}

func (d *desk) must(input string, args ...string) string {
	d.t.Helper()
	out, err := d.run(input, args...)
	if err != nil {
		d.t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func material(t *testing.T) []*lab.Lab { return materialFor(t, "troubleshooting") }

func materialFor(t *testing.T, round string) (labs []*lab.Lab) {
	t.Helper()
	all, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range all {
		content, err := interview.Load(l)
		if err != nil {
			t.Fatal(err)
		}
		if content.Set(round, "mid") != nil {
			labs = append(labs, l)
		}
	}
	return labs
}

var begin = []string{"--level", "mid", "--round", "troubleshooting"}

func TestAWholeInterview(t *testing.T) {
	d := newDesk(t)
	l := material(t)[0]
	content, err := interview.Load(l)
	if err != nil {
		t.Fatal(err)
	}
	set := content.Set("troubleshooting", "mid")
	first := set.Questions[0]

	out := d.must("", begin...)
	for _, want := range []string{"45 minutes", "Years of experience are a guide", "question 1 of 5", first.Prompt[:30]} {
		if !strings.Contains(out, want) {
			t.Errorf("start does not show %q:\n%s", want, out)
		}
	}
	hidden := func(out string) {
		t.Helper()
		for _, example := range []string{first.Examples.NotYet, first.Examples.Good, first.Examples.Strong} {
			if strings.Contains(strings.Join(strings.Fields(out), " "), example) {
				t.Fatalf("an example is shown before it may be:\n%s", out)
			}
		}
	}
	d.past = 5 * time.Minute
	hidden(out + d.must("", "status"))
	if _, err := d.run("", "next"); err == nil {
		t.Fatal("next without an answer")
	}
	hidden(d.seen.String())
	hidden(d.must("I would restore it\ninto a scratch database\n.\nan error\n.\nnot much\n.\n", "answer"))
	if _, err := d.run("again\n.\n", "answer"); err == nil {
		t.Fatal("a second answer was accepted")
	}
	out = d.must("2\n", "next")
	if !strings.Contains(out, "Strong") || !strings.Contains(out, "question 2 of 5") {
		t.Fatalf("next:\n%s", out)
	}
	out = d.must("", "hint")
	if flat := strings.Join(strings.Fields(out), " "); !strings.Contains(flat, "Hint 1 of") || strings.Contains(flat, "`refault shell`") {
		t.Fatalf("hint:\n%s", out)
	}
	d.failChecks(true)
	if _, err := d.run("", "check"); !errors.Is(err, ErrChecksFailed) {
		t.Fatalf("a failing check: %v", err)
	}
	d.past = 10 * time.Minute
	if out = d.must("", "pause"); !strings.Contains(out, "35:00 left") {
		t.Fatalf("pause:\n%s", out)
	}
	d.past = 2 * time.Hour
	for _, command := range []string{"answer", "check", "hint", "shell", "files", "logs", "next"} {
		if _, err := d.run("", command); err == nil || !strings.Contains(err.Error(), "paused") {
			t.Errorf("%s while paused: %v", command, err)
		}
	}
	if out = d.must("", "resume"); !strings.Contains(out, "35:00 left") {
		t.Fatalf("resume:\n%s", out)
	}
	d.failChecks(false)
	d.past += 8 * time.Minute
	if out = d.must("", "check"); !strings.Contains(out, "4 of 4 checks passed. 27:00 left") {
		t.Fatalf("check:\n%s", out)
	}
	if _, err := d.run("", "report"); err == nil {
		t.Fatal("a report while the interview is open")
	}
	d.must("", "finish")

	out = d.must("", "report")
	for _, want := range []string{l.Title, l.Source.URL, "Time used: 18:00 of 45:00", "Pauses: 1. Hints: 1.",
		"4 of 4 passed", "Investigation: good", "You wrote: I would restore it", "To reach strong", "The cause: not answered", "practice lab"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	if markdown := d.must("", "report", "1", "--markdown"); !strings.Contains(markdown, "# Interview report 1") || !strings.Contains(markdown, "> into a scratch database") {
		t.Errorf("markdown:\n%s", markdown)
	}
	if out = d.must("", "list"); !strings.Contains(out, l.Title) {
		t.Errorf("list:\n%s", out)
	}
	d.must("n\n", "delete", "1")
	d.must("", "report", "1")
	d.must("", "delete", "1", "--yes")
	if _, err := os.Stat(filepath.Join(d.home, "interviews", "1")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("something of the deleted interview is left: %v", err)
	}
	calls, err := os.ReadFile(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "calls"))
	if err != nil || !strings.Contains(string(calls), "down --volumes --remove-orphans --rmi local") {
		t.Fatalf("the containers and images were not removed: %v\n%s", err, calls)
	}
}

func TestTimeRunsOutDuringACheck(t *testing.T) {
	d := newDesk(t)
	d.must("", begin...)
	bin := filepath.SplitList(os.Getenv("PATH"))[0]
	d.past = 44 * time.Minute
	// The fake check takes "two minutes": the clock jumps while it runs.
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	var out bytes.Buffer
	app := &App{In: strings.NewReader(""), Out: &out, clock: func() interview.Reading {
		past := d.past
		if calls, _ := os.ReadFile(filepath.Join(bin, "calls")); strings.Contains(string(calls), " exec ") {
			past += 2 * time.Minute
		}
		return interview.Reading{Wall: start.Add(past), Uptime: time.Hour + past, Boot: "a"}
	}}
	if err := app.Run(context.Background(), []string{"interview", "check"}); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "the time is over") && !strings.Contains(out.String(), "The time is over") {
		t.Fatalf("check:\n%s", out.String())
	}
	d.past = 46 * time.Minute
	if _, err := d.run("", "check"); err == nil || !strings.Contains(err.Error(), "time is over") {
		t.Fatalf("a check after the time: %v", err)
	}
	if _, err := d.run("", "resume"); err == nil {
		t.Fatal("resume without choosing to go on without the clock")
	}
	d.must("", "resume", "--no-clock")
	d.must("", "check")
}

func TestInterviewLeavesTheLearnersLabAlone(t *testing.T) {
	d := newDesk(t)
	must(t, "start", labID)
	must(t, "predict", "my own guess")
	state := filepath.Join(d.home, "state.json")
	script := filepath.Join(d.home, "labs", labID, "backup", "backup.sh")
	if err := os.WriteFile(script, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	d.must("", begin...)
	d.must("", "check")
	d.must("", "finish")
	after, err := os.ReadFile(state)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("an interview changed the learner's progress: %v\n%s", err, after)
	}
	if content, _ := os.ReadFile(script); string(content) != "edited\n" {
		t.Fatalf("an interview changed the learner's files: %q", content)
	}
	// And resetting the lab does not touch the interview.
	must(t, "reset", "--yes")
	d.must("", "report", "1")
}

// Nothing shown or named during a surprise interview may give the lab away.
func TestSurpriseSaysNothingAboutTheLab(t *testing.T) {
	for _, round := range interview.Rounds {
		for i, l := range materialFor(t, round.ID) {
			for _, level := range round.Levels {
				// Not the id: the test's temporary folder is named after the subtest.
				t.Run(round.ID+"-"+strconv.Itoa(i)+"-"+level, func(t *testing.T) {
					d := newDesk(t)
					d.pick = i
					begin := []string{"--level", level, "--round", round.ID}
					if l.Elevated {
						begin = append(begin, "--yes") // Agreed to, as a learner would be asked.
					}
					d.must("", begin...)
					d.must("", "status")
					// Every question, its follow-ups and its examples, and every hint.
					for range round.Skills {
						d.must("an answer\n.\n\n.\n\n.\n", "answer")
						d.must("3\n", "next")
					}
					if round.Runs {
						for range l.Hints {
							d.must("", "hint")
						}
						d.failChecks(true)
						_, _ = d.run("", "check")
						d.must("", "files")
					}
					d.must("", "pause")
					d.must("", "resume")
					d.must("", "--guide")
					_, _ = d.run("", "report")
					_, _ = d.run("", begin...)
					d.must("", "list")

					record, err := (interview.Store{Home: d.home}).Load(1)
					if err != nil || record.Lab != l.ID {
						t.Fatalf("the test did not get the lab it asked for: %v %v", record, err)
					}
					guide, err := os.ReadFile(filepath.Join(d.home, "interviews", "1", "interviewer-guide.html"))
					if err != nil {
						t.Fatal(err)
					}
					calls, err := os.ReadFile(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "calls"))
					if round.Runs && err != nil {
						t.Fatal(err)
					}
					everything := d.seen.String() + string(guide) + string(calls)
					err = filepath.WalkDir(filepath.Join(d.home, "interviews"), func(name string, _ fs.DirEntry, err error) error {
						everything += "\n" + strings.TrimPrefix(name, d.home)
						return err
					})
					if err != nil {
						t.Fatal(err)
					}
					flat := strings.ToLower(strings.Join(strings.Fields(everything), " "))
					secrets := []string{l.Title, l.ID}
					for _, q := range l.Questions {
						for _, o := range q.Options {
							if q.Stage == lab.StageCause && o.Correct {
								secrets = append(secrets, strings.TrimRight(o.Text, "."))
							}
						}
					}
					for _, secret := range secrets {
						if strings.Contains(flat, strings.ToLower(secret)) {
							t.Errorf("%q (%s) appears during the interview", secret, l.ID)
						}
					}
					// The same for what the lab's own files would show in its containers.
					if !round.Runs {
						return
					}
					err = fs.WalkDir(refault.Labs, "labs/"+l.ID+"/workspace", func(name string, e fs.DirEntry, err error) error {
						if err != nil || e.IsDir() {
							return err
						}
						text, err := fs.ReadFile(refault.Labs, name)
						for _, secret := range secrets {
							if strings.Contains(strings.ToLower(string(text)), strings.ToLower(secret)) {
								t.Errorf("%s holds %q", name, secret)
							}
						}
						return err
					})
					if err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

func TestADesignReviewRunsNothing(t *testing.T) {
	d := newDesk(t)
	out := d.must("", "--level", "senior", "--round", "design-review")
	if !strings.Contains(out, "invented for this exercise") || strings.Contains(out, "The checks that count") {
		t.Fatalf("start:\n%s", out)
	}
	for _, command := range []string{"check", "shell", "logs", "files", "hint"} {
		if _, err := d.run("", command); err == nil || !strings.Contains(err.Error(), "runs nothing") {
			t.Errorf("%s: %v", command, err)
		}
	}
	d.must("a design\n.\n\n.\n\n.\n", "answer")
	d.must("2\n", "next")
	d.must("", "pause")
	d.must("", "resume")
	d.must("", "--guide")
	d.must("", "finish")
	report := d.must("", "report")
	if !strings.Contains(report, "nothing was measured") || strings.Contains(report, "Tell it as a story") {
		t.Errorf("report:\n%s", report)
	}
	calls, _ := os.ReadFile(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "calls"))
	if len(calls) > 0 {
		t.Errorf("docker was called:\n%s", calls)
	}
}

func TestSystemsQuestions(t *testing.T) {
	d := newDesk(t)
	out := d.must("", "--level", "mid", "--round", "systems")
	if !strings.Contains(out, "question 1 of 5") || strings.Contains(out, "The lab you finished") {
		t.Fatalf("start:\n%s", out)
	}
	d.must("an answer\n.\n\n.\n\n.\n", "answer")
	if next := d.must("2\n", "next"); !strings.Contains(next, "Read more") || !strings.Contains(next, "https://") {
		t.Errorf("next shows no source:\n%s", next)
	}
	d.must("", "--guide")
	d.must("", "finish")
	report := d.must("", "report")
	if !strings.Contains(report, "Linux: good") || strings.Contains(report, "The lab was") || strings.Contains(report, "Tell it as a story") {
		t.Errorf("report:\n%s", report)
	}
	d.must("", "list")
	d.must("", "delete", "1", "--yes")
	calls, _ := os.ReadFile(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "calls"))
	if len(calls) > 0 {
		t.Errorf("docker was called:\n%s", calls)
	}
}

func TestIncidentStory(t *testing.T) {
	d := newDesk(t)
	begin := []string{"--level", "senior", "--round", "incident-story"}
	if _, err := d.run("", begin...); err == nil || !strings.Contains(err.Error(), "finished") {
		t.Fatalf("with no finished lab: %v", err)
	}
	// Pass a lab in a troubleshooting interview, then tell its story.
	d.must("", "--level", "mid", "--round", "troubleshooting")
	d.must("", "check")
	d.must("", "finish")
	l := material(t)[0]
	out := d.must("", begin...)
	if !strings.Contains(out, l.Title) || !strings.Contains(out, "practice lab") {
		t.Fatalf("start:\n%s", out)
	}
	d.must("an answer\n.\n\n.\n\n.\n", "answer")
	d.must("3\n", "next")
	d.must("", "finish")
	content, err := interview.Load(l)
	if err != nil {
		t.Fatal(err)
	}
	report := d.must("", "report")
	flat := strings.Join(strings.Fields(report), " ")
	if !strings.Contains(flat, "What people saw: strong") || !strings.Contains(flat, content.Story.Saw) {
		t.Errorf("report:\n%s", report)
	}
}
