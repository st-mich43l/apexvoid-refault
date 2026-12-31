package cli

// The interview commands. The rules are in internal/interview; this file reads
// input, runs Docker and prints.

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/interview"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

const interviewUsage = `Interview practice

  refault interview --level <level> --round <round>   Start one; without options, it asks
  refault interview --role <role> --level <level>     Start one from a role's path of labs
  refault interview status     Time left, the question and the last check
  refault interview answer     Write down your answer to the question
  refault interview next       See examples for your answer, rate it, go on
  refault interview check      Run the checks that count at your level
  refault interview shell      Open a shell inside the interview's lab
  refault interview files      Show where your files are
  refault interview logs       Show recent logs
  refault interview hint       Ask for help; it is recorded
  refault interview pause      Stop the clock
  refault interview resume     Start it again; --no-clock carries on after time is over
  refault interview finish     End the interview
  refault interview list       Show your interviews
  refault interview report     Show a report: [number] [--markdown]
  refault interview delete     Delete one and everything in it: <number> [--yes]
  refault interview --guide    Write a page for a friend who interviews you
  Add --yes to agree, without being asked, to a system that needs wide permissions.
`

var skillNames = map[string]string{
	"reading":       "Reading the code",
	"change":        "The change",
	"proof":         "Proof",
	"risk":          "Risk",
	"scope":         "Scope",
	"design":        "The design",
	"failure":       "Failure",
	"trade-offs":    "Trade-offs",
	"rollout":       "Rollout",
	"linux":         "Linux",
	"networks":      "Networks",
	"databases":     "Databases",
	"containers":    "Containers",
	"observability": "Observability",
	"saw":           "What people saw",
	"found":         "How you found it",
	"changed":       "What you changed",
	"next":          "What you would do next",
	"investigation": "Investigation",
	"cause":         "The cause",
	"fix":           "The fix",
	"prevention":    "Prevention",
	"communication": "Communication",
}

// visit is one command on one interview.
type visit struct {
	store   interview.Store
	r       *interview.Record
	lab     *lab.Lab
	content *interview.Content
	set     *interview.Set
}

func (a *App) now() interview.Reading {
	if a.clock != nil {
		return a.clock()
	}
	return interview.Now()
}

// input is one reader for every prompt, so nothing typed ahead is lost.
func (a *App) input() *bufio.Reader {
	if a.reader == nil {
		a.reader = bufio.NewReader(a.In)
	}
	return a.reader
}

func (a *App) line() string {
	text, _ := a.input().ReadString('\n')
	return strings.TrimSpace(text)
}

// block reads lines up to one that holds only a full stop, or the end of input.
func (a *App) block() string {
	var lines []string
	for {
		text, err := a.input().ReadString('\n')
		if strings.TrimSpace(text) == "." {
			break
		}
		lines = append(lines, strings.TrimRight(text, "\r\n"))
		if err != nil {
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (a *App) interview(ctx context.Context, args []string) error {
	home, err := state.Home()
	if err != nil {
		return err
	}
	store := interview.Store{Home: home}
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
			fmt.Fprint(a.Out, interviewUsage)
			return nil
		}
		return a.interviewBegin(ctx, store, args)
	}
	name, rest := args[0], args[1:]
	switch name {
	case "help":
		fmt.Fprint(a.Out, interviewUsage)
		return nil
	case "list":
		return a.interviewList(store)
	case "report":
		return a.interviewReport(store, rest)
	case "delete":
		return a.interviewDelete(ctx, store, rest)
	}
	commands := map[string]func(context.Context, *visit, []string) error{
		"status": a.interviewStatus, "answer": a.interviewAnswer, "next": a.interviewNext,
		"check": a.interviewCheck, "shell": a.interviewShell, "files": a.interviewFiles,
		"logs": a.interviewLogs, "hint": a.interviewHint, "pause": a.interviewPause,
		"resume": a.interviewResume, "finish": a.interviewFinish,
	}
	needsSystem := map[string]bool{"check": true, "shell": true, "files": true, "logs": true, "hint": true}
	run, ok := commands[name]
	if !ok {
		return fmt.Errorf("unknown interview command %q. Run `refault interview help` to see them all", name)
	}
	v, err := a.openVisit(store)
	if err != nil {
		return err
	}
	if needsSystem[name] && !v.r.Runs() {
		return fmt.Errorf("this round runs nothing, so there is no %q. Answer with `refault interview answer`", name)
	}
	return run(ctx, v, rest)
}

func (a *App) openVisit(store interview.Store) (*visit, error) {
	list, err := store.List()
	if err != nil {
		return nil, err
	}
	r := interview.Open(list)
	if r == nil {
		return nil, errors.New("no interview is open. Start one with `refault interview`")
	}
	return a.visitOf(store, r)
}

func (a *App) visitOf(store interview.Store, r *interview.Record) (*visit, error) {
	v := &visit{store: store, r: r}
	if r.Lab != "" {
		l, err := a.find(r.Lab)
		if err != nil {
			return nil, errors.New("this interview's lab is not part of this version of refault")
		}
		content, err := interview.Load(l)
		if err != nil {
			return nil, errors.New("this interview's material could not be read")
		}
		v.lab, v.content = l, content
		v.set = content.Sets(r.Round)[r.Level]
	}
	shared, err := interview.LoadShared(refault.Interviews)
	if err != nil {
		return nil, errors.New("the interview material could not be read")
	}
	if set := shared[r.Round][r.Level]; set != nil {
		v.set = set
		if r.Round == "systems" {
			v.set = set.Only(r.Order)
		}
	}
	if v.set == nil {
		return nil, errors.New("this version of refault no longer has the material for this interview")
	}
	r.Advance(a.now())
	return v, nil
}

// reload reads the record again after a wait, so that what another terminal did
// meanwhile is not overwritten.
func (a *App) reload(v *visit) error {
	r, err := v.store.Load(v.r.ID)
	if err != nil {
		return err
	}
	r.Advance(a.now())
	v.r = r
	return nil
}

func (v *visit) project(out io.Writer) docker.Project {
	return docker.Project{Name: v.store.Project(v.r.ID), Dir: v.store.Workspace(v.r.ID), Out: out}
}

// refuse turns a rule into what to do next.
func refuse(err error) error {
	switch {
	case errors.Is(err, interview.ErrTimeOver):
		return errors.New("the time is over. Your work is kept: end with `refault interview finish`, or carry on with `refault interview resume --no-clock`")
	case errors.Is(err, interview.ErrPaused):
		return errors.New("the interview is paused. `refault interview resume` starts the clock again")
	case errors.Is(err, interview.ErrNotAnswered):
		return errors.New("answer the question first: `refault interview answer`")
	case errors.Is(err, interview.ErrAnswered):
		return errors.New("you have answered this question, and the answer stays as it is. `refault interview next` goes on")
	case errors.Is(err, interview.ErrNoQuestions):
		return errors.New("there are no more questions. `refault interview finish` when you are done")
	case errors.Is(err, interview.ErrEmpty):
		return errors.New("nothing was written, so nothing was saved")
	}
	return err
}

func (a *App) interviewBegin(ctx context.Context, store interview.Store, args []string) error {
	flags := flag.NewFlagSet("interview", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	levelFlag := flags.String("level", "", "")
	roundFlag := flags.String("round", "", "")
	roleFlag := flags.String("role", "", "")
	guide := flags.Bool("guide", false, "")
	yes := flags.Bool("yes", false, "")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return errors.New("usage: refault interview [--role <role>] --level <level> --round <round>. `refault interview help` shows the rest")
	}
	if *guide {
		v, err := a.openVisit(store)
		if err != nil {
			return errors.New("start the interview first; the guide is written for it. Then run `refault interview --guide`")
		}
		return a.interviewGuide(v)
	}
	list, err := store.List()
	if err != nil {
		return err
	}
	if open := interview.Open(list); open != nil {
		return fmt.Errorf("interview %d is still open. See it with `refault interview status`, or end it with `refault interview finish`", open.ID)
	}

	var role *interview.Role
	if *roleFlag != "" {
		if role, err = a.role(*roleFlag); err != nil {
			return err
		}
	}
	if *levelFlag == "" {
		fmt.Fprintln(a.Out, "Which level? Years of experience are a guide, not a rule.")
		for _, l := range interview.Levels {
			fmt.Fprintf(a.Out, "  %-8s %s\n", l.ID, l.Who)
		}
		fmt.Fprint(a.Out, "Level: ")
		*levelFlag = a.line()
	}
	level, ok := interview.FindLevel(*levelFlag)
	if !ok {
		return fmt.Errorf("%q is not a level. Choose entry, mid, senior or staff", *levelFlag)
	}
	previous := ""
	for _, r := range list {
		if r.Lab != "" {
			previous = r.Lab
		}
	}
	pick := a.pick
	if pick == nil {
		pick = rand.IntN
	}
	var round interview.Round
	var chosen chosen
	switch {
	case *roundFlag == "" && role != nil:
		if round, chosen, err = a.chooseForRole(*role, level, list, previous, pick); err != nil {
			return err
		}
	default:
		if *roundFlag == "" {
			fmt.Fprintln(a.Out, "Which round?")
			for _, r := range interview.Rounds {
				fmt.Fprintf(a.Out, "  %-16s %d min  %s\n", r.ID, r.Minutes, r.What)
			}
			fmt.Fprint(a.Out, "Round: ")
			*roundFlag = a.line()
		}
		var ok bool
		if round, ok = interview.FindRound(*roundFlag); !ok {
			return fmt.Errorf("%q is not a round. Choose troubleshooting, code-change, systems, design-review or incident-story", *roundFlag)
		}
		if chosen, err = a.choose(round, level, role, list, previous, pick); err != nil {
			return err
		}
	}
	if round.Runs {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
	}
	l, content, set, seen := chosen.lab, chosen.content, chosen.set, chosen.seen
	labID := ""
	if l != nil {
		labID = l.ID
	}
	if round.Runs {
		if ok, err := a.consent(l, "This interview's system", *yes); !ok {
			return err
		}
	}
	number := interview.NextID(list)
	// Clear away what an interrupted start may have left.
	if err := store.Delete(number); err != nil {
		return err
	}
	if round.Runs {
		if err := a.startSystem(ctx, store, number, l); err != nil {
			return err
		}
	}
	r := interview.New(number, level, round, labID, seen, set, a.now())
	if role != nil {
		r.Role = role.ID
	}
	if err := store.Save(r); err != nil {
		return err
	}
	v := &visit{store: store, r: r, lab: l, content: content, set: set}

	fmt.Fprintf(a.Out, "\nInterview %d: %s, %s. %d minutes, starting now.\n", r.ID, level.Name, strings.ToLower(round.Name), round.Minutes)
	fmt.Fprintf(a.Out, "%s: %s. Years of experience are a guide, not a rule.\n", level.Name, level.Who)
	if role != nil {
		fmt.Fprintf(a.Out, "Path: %s.\n", role.Name)
		if role.Thin() && round.Runs {
			fmt.Fprintln(a.Out, "This path has too few labs to prepare from, so expect to meet the same system again.")
		}
	}
	if seen {
		of := "of this round"
		if role != nil {
			of = "on this path for this round"
		}
		fmt.Fprintf(a.Out, "You have passed every lab %s, so you have seen this one before.\n", of)
	}
	if err := a.printTask(v); err != nil {
		return err
	}
	if round.Runs {
		fmt.Fprintf(a.Out, "\nYour files: %s\nLook around with `refault interview shell` and `logs`. Test your fix with `check`.\n", store.Workspace(number))
	}
	a.printQuestion(v)
	return nil
}

// startSystem unpacks the interview's own copy of the lab and starts it.
func (a *App) startSystem(ctx context.Context, store interview.Store, number int, l *lab.Lab) error {
	var log strings.Builder
	project := docker.Project{Name: store.Project(number), Dir: store.Workspace(number), Out: &log}
	if err := l.Unpack(project.Dir); err != nil {
		return err
	}
	_ = project.Destroy(ctx)
	log.Reset()
	fmt.Fprintln(a.Out, "Setting up your system. The clock starts when it is ready.")
	if err := project.Up(ctx); err != nil {
		clean := context.WithoutCancel(ctx)
		return errors.Join(fmt.Errorf("the system did not start: %w\n%s", err, log.String()), project.Destroy(clean), store.Delete(number))
	}
	return nil
}

// chosen is what an interview will be about.
type chosen struct {
	lab     *lab.Lab // Nil for systems questions.
	content *interview.Content
	set     *interview.Set
	seen    bool
}

// role finds a role path by its id.
func (a *App) role(id string) (*interview.Role, error) {
	roles, err := interview.LoadRoles(refault.Interviews, a.labs)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, r := range roles {
		if strings.EqualFold(r.ID, id) {
			return &r, nil
		}
		ids = append(ids, r.ID)
	}
	return nil, fmt.Errorf("%q is not a role. Choose one of: %s", id, strings.Join(ids, ", "))
}

// chooseForRole takes the first of the path's rounds, the least practised one
// first, that has something to ask at this level.
func (a *App) chooseForRole(role interview.Role, level interview.Level, list []*interview.Record, previous string, pick func(int) int) (interview.Round, chosen, error) {
	var reasons []string
	for _, id := range interview.RoundsToTry(role, level.ID, list) {
		round, _ := interview.FindRound(id)
		c, err := a.choose(round, level, &role, list, previous, pick)
		if err == nil {
			return round, c, nil
		}
		reasons = append(reasons, err.Error())
	}
	return interview.Round{}, chosen{}, fmt.Errorf("the %s path has no round to offer at %s: %s", role.Name, level.ID, strings.Join(reasons, "; "))
}

// choose finds the material for a round and level. A role limits the labs to
// those of its path.
func (a *App) choose(round interview.Round, level interview.Level, role *interview.Role, list []*interview.Record, previous string, pick func(int) int) (chosen, error) {
	shared, err := interview.LoadShared(refault.Interviews)
	if err != nil {
		return chosen{}, err
	}
	if round.ID == "systems" {
		set := shared[round.ID][level.ID]
		if set == nil {
			return chosen{}, fmt.Errorf("the %s round is not written yet for %s", round.ID, level.ID)
		}
		var asked []string
		for _, r := range list {
			if r.Round == round.ID {
				asked = append(asked, r.Order...)
			}
		}
		return chosen{set: interview.Draw(set, asked, pick)}, nil
	}

	// An incident story takes its questions from the shared material, and can be
	// about any lab that has a story.
	material := round.ID
	if round.ID == "incident-story" {
		material = "troubleshooting"
	}
	candidates, levels, err := a.candidates(material, level.ID, list)
	if err != nil {
		return chosen{}, err
	}
	if role != nil {
		candidates = slices.DeleteFunc(candidates, func(c interview.Candidate) bool { return !slices.Contains(role.Labs, c.Lab) })
		if len(candidates) == 0 && len(levels) > 0 && slices.Contains(levels, level.ID) {
			return chosen{}, fmt.Errorf("no lab on the %s path has material for the %s round", role.Name, round.ID)
		}
	}
	if len(candidates) == 0 {
		if len(levels) == 0 {
			return chosen{}, fmt.Errorf("the %s round is not written yet", round.ID)
		}
		return chosen{}, fmt.Errorf("the %s round is not written yet for %s. It is for: %s", round.ID, level.ID, strings.Join(levels, ", "))
	}
	var id string
	var seen bool
	if round.ID == "incident-story" {
		if id, err = interview.ChooseFinished(candidates, previous, pick); err != nil {
			return chosen{}, fmt.Errorf("%w. Pass one with `refault check` or in an interview, then come back", err)
		}
	} else if id, seen, err = interview.Choose(candidates, previous, pick); err != nil {
		return chosen{}, err
	}
	l, err := a.find(id)
	if err != nil {
		return chosen{}, err
	}
	content, err := interview.Load(l)
	if err != nil {
		return chosen{}, err
	}
	set := content.Set(round.ID, level.ID)
	if round.ID == "incident-story" {
		set = shared[round.ID][level.ID]
	}
	if set == nil {
		return chosen{}, fmt.Errorf("the %s round is not written yet for %s", round.ID, level.ID)
	}
	return chosen{lab: l, content: content, set: set, seen: seen}, nil
}

// candidates lists the labs with material for a round and level, and the levels
// that have material for the round at all.
func (a *App) candidates(round, level string, list []*interview.Record) ([]interview.Candidate, []string, error) {
	var candidates []interview.Candidate
	has := map[string]bool{}
	for _, l := range a.labs {
		content, err := interview.Load(l)
		if err != nil {
			return nil, nil, err
		}
		for _, other := range interview.Levels {
			has[other.ID] = has[other.ID] || content.Set(round, other.ID) != nil
		}
		if content.Set(round, level) == nil {
			continue
		}
		passed := a.state.Labs[l.ID] != nil && a.state.Labs[l.ID].PassedAt != nil
		for _, r := range list {
			passed = passed || (r.Lab == l.ID && r.Passed())
		}
		candidates = append(candidates, interview.Candidate{Lab: l.ID, Passed: passed})
	}
	var levels []string
	for _, other := range interview.Levels {
		if has[other.ID] {
			levels = append(levels, other.ID)
		}
	}
	return candidates, levels, nil
}

// printTask shows what the interviewer says, and what has to be true at the end.
func (a *App) printTask(v *visit) error {
	fmt.Fprintf(a.Out, "\nThe interviewer says\n%s\n", wrap(v.set.Opening, "  "))
	if !v.r.Runs() {
		if len(v.set.Numbers) > 0 {
			fmt.Fprintln(a.Out, "\nNumbers to reason with, invented for this exercise")
			for _, number := range v.set.Numbers {
				fmt.Fprintln(a.Out, wrap(number, "  "))
			}
		}
		if v.lab != nil && v.r.Round == "incident-story" {
			fmt.Fprintf(a.Out, "\nThe lab you finished\n  %s\n", v.lab.Title)
		}
		fmt.Fprintln(a.Out, "\nNothing runs in this round. Talk it through, and draw if it helps.")
		return nil
	}
	brief, err := v.lab.Text("BRIEF.md")
	if err != nil {
		return err
	}
	// Only this part of the brief: the rest names the lab.
	if _, done, ok := strings.Cut(brief, "## What must be true when you finish"); ok {
		fmt.Fprintf(a.Out, "\nDone means\n%s\n", strings.TrimSpace(done))
	}
	fmt.Fprintln(a.Out, "\nThe checks that count")
	for _, c := range v.requiredChecks() {
		fmt.Fprintf(a.Out, "  - %s\n", c.Title)
	}
	if len(v.set.Checks) < len(v.lab.Checks) {
		fmt.Fprintln(a.Out, "At this level only these count. The rest of what is above is for higher levels.")
	}
	return nil
}

func (v *visit) requiredChecks() []lab.Check {
	var checks []lab.Check
	if v.lab == nil {
		return nil // Systems questions are not about a lab.
	}
	for _, c := range v.lab.Checks {
		if slices.Contains(v.set.Checks, c.ID) {
			checks = append(checks, c)
		}
	}
	return checks
}

func (a *App) printQuestion(v *visit) {
	q, number, total, ok := v.r.Current(v.set)
	if !ok {
		fmt.Fprintln(a.Out, "\nThat was the last question. Finish your fix, then `refault interview finish`.")
		return
	}
	fmt.Fprintf(a.Out, "\nThe interviewer asks (question %d of %d)\n%s\n", number, total, wrap(q.Prompt, "  "))
	if v.r.Answered(q.ID) {
		fmt.Fprintln(a.Out, "You have answered it. `refault interview next` shows the examples.")
		return
	}
	fmt.Fprintln(a.Out, "Say it out loud first, then note the main points with `refault interview answer`.")
}

func minutes(d time.Duration) string {
	seconds := int(d / time.Second)
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func timeLeft(r *interview.Record) string {
	switch {
	case r.Clock.Over():
		return "the time is over"
	case r.Clock.Untimed:
		return "no clock now, " + minutes(r.Clock.Used) + " used"
	case !r.Clock.Running:
		return "paused, " + minutes(r.Clock.Left()) + " left"
	}
	return minutes(r.Clock.Left()) + " left"
}

func (a *App) interviewStatus(_ context.Context, v *visit, _ []string) error {
	level, _ := interview.FindLevel(v.r.Level)
	round, _ := interview.FindRound(v.r.Round)
	fmt.Fprintf(a.Out, "Interview %d: %s, %s. %s.\n", v.r.ID, level.Name, strings.ToLower(round.Name), capitalise(timeLeft(v.r)))
	if role, err := a.role(v.r.Role); v.r.Role != "" && err == nil {
		fmt.Fprintf(a.Out, "Path: %s.\n", role.Name)
	}
	if err := a.printTask(v); err != nil {
		return err
	}
	if run := v.r.Checks; !v.r.Runs() {
		// Nothing to check.
	} else if run != nil {
		fmt.Fprintf(a.Out, "\nLast check, %s into the interview: %d of %d passed\n", minutes(run.At), run.Passed(), len(run.Results))
		a.printResults(run.Results)
	} else {
		fmt.Fprintln(a.Out, "\nYou have not run the checks yet.")
	}
	a.printQuestion(v)
	if v.r.Clock.Over() {
		fmt.Fprintln(a.Out, "\nEnd with `refault interview finish`, or carry on with `refault interview resume --no-clock`.")
	}
	return v.store.Save(v.r)
}

func (a *App) printResults(results []interview.CheckResult) {
	for _, result := range results {
		mark := "FAIL"
		if result.Passed {
			mark = "PASS"
		}
		fmt.Fprintf(a.Out, "%s  %s\n", mark, result.Title)
	}
}

func (a *App) interviewAnswer(_ context.Context, v *visit, _ []string) error {
	if err := v.r.Allowed(); err != nil {
		return refuse(err)
	}
	q, number, total, ok := v.r.Current(v.set)
	if !ok {
		return refuse(interview.ErrNoQuestions)
	}
	if v.r.Answered(q.ID) {
		return refuse(interview.ErrAnswered)
	}
	fmt.Fprintf(a.Out, "Question %d of %d (%s)\n%s\n", number, total, timeLeft(v.r), wrap(q.Prompt, "  "))
	fmt.Fprintln(a.Out, "Write your answer. End with a line holding only a full stop, or press Ctrl-D.")
	text := a.block()
	if text == "" {
		return refuse(interview.ErrEmpty)
	}
	var followUps []string
	for _, follow := range q.FollowUps {
		fmt.Fprintf(a.Out, "\nThe interviewer follows up\n%s\n", wrap(follow, "  "))
		followUps = append(followUps, a.block())
	}
	if err := a.reload(v); err != nil {
		return err
	}
	if now, _, _, ok := v.r.Current(v.set); !ok || now.ID != q.ID {
		return errors.New("the interview moved on in another terminal, so this answer was not saved")
	}
	if err := v.r.Answer(a.now(), v.set, text, followUps); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	if v.r.Clock.Over() {
		fmt.Fprintln(a.Out, "\nThe time ran out while you were writing. Your answer is kept.")
	}
	fmt.Fprintln(a.Out, "\nSaved. `refault interview next` shows what a good answer sounds like, and asks you to rate yours.")
	return nil
}

func (a *App) interviewNext(_ context.Context, v *visit, _ []string) error {
	// Looking back at an answer is allowed after the time has ended.
	if err := v.r.Allowed(); errors.Is(err, interview.ErrPaused) {
		return refuse(err)
	}
	q, err := v.r.Examples(v.set)
	if err != nil {
		return refuse(err)
	}
	fmt.Fprintf(a.Out, "%s\n\nNot yet\n%s\nGood\n%s\nStrong\n%s\n", q.Prompt,
		wrap(q.Examples.NotYet, "  "), wrap(q.Examples.Good, "  "), wrap(q.Examples.Strong, "  "))
	if len(q.AlsoAccept) > 0 {
		fmt.Fprintf(a.Out, "Also as good\n%s\n", wrap(strings.Join(q.AlsoAccept, " "), "  "))
	}
	if q.Source != nil {
		fmt.Fprintf(a.Out, "Read more\n  %s\n  %s\n", q.Source.Name, q.Source.URL)
	}
	fmt.Fprint(a.Out, "\nHow was yours? 1 not yet, 2 good, 3 strong, or Enter to leave it unrated: ")
	rating := map[string]string{"1": interview.NotYet, "2": interview.Good, "3": interview.Strong}
	choice := strings.ToLower(a.line())
	if named, ok := rating[choice]; ok {
		choice = named
	}
	if choice != "" && choice != interview.NotYet && choice != interview.Good && choice != interview.Strong {
		return errors.New("that is not a rating, so nothing changed. Run `refault interview next` again")
	}
	if err := a.reload(v); err != nil {
		return err
	}
	if now, _, _, ok := v.r.Current(v.set); !ok || now.ID != q.ID {
		return errors.New("the interview moved on in another terminal")
	}
	if err := v.r.Rate(v.set, choice); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	if v.r.Clock.Over() {
		fmt.Fprintln(a.Out, "\nThe time is over. End with `refault interview finish`, or carry on with `refault interview resume --no-clock`.")
		return nil
	}
	a.printQuestion(v)
	return nil
}

func (a *App) interviewCheck(ctx context.Context, v *visit, _ []string) error {
	if err := v.r.Allowed(); err != nil {
		return refuse(err)
	}
	started := v.r.Clock.Used
	results, err := a.runner.RunChecks(ctx, v.project(a.Out), v.lab, v.requiredChecks())
	if err != nil {
		return err
	}
	if err := a.reload(v); err != nil {
		return err
	}
	saved := make([]interview.CheckResult, len(results))
	for i, c := range v.requiredChecks() {
		saved[i] = interview.CheckResult{ID: c.ID, Title: c.Title, Passed: results[i].Passed}
	}
	if err := v.r.Record(started, saved); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "\n%d of %d checks passed. %s.\n", v.r.Checks.Passed(), len(saved), capitalise(timeLeft(v.r)))
	if v.r.Clock.Over() {
		fmt.Fprintln(a.Out, "The results are kept. End with `refault interview finish`, or carry on with `refault interview resume --no-clock`.")
	}
	if !v.r.Passed() {
		return ErrChecksFailed
	}
	return nil
}

func (a *App) interviewShell(ctx context.Context, v *visit, args []string) error {
	if errors.Is(v.r.Allowed(), interview.ErrPaused) {
		return refuse(interview.ErrPaused)
	}
	service := v.lab.Shell
	if len(args) > 0 {
		service = args[0]
	}
	return shellError(v.project(a.Out).Shell(ctx, service))
}

func (a *App) interviewLogs(ctx context.Context, v *visit, args []string) error {
	if errors.Is(v.r.Allowed(), interview.ErrPaused) {
		return refuse(interview.ErrPaused)
	}
	return v.project(a.Out).Logs(ctx, args...)
}

func (a *App) interviewFiles(_ context.Context, v *visit, _ []string) error {
	if errors.Is(v.r.Allowed(), interview.ErrPaused) {
		return refuse(interview.ErrPaused)
	}
	dir := v.store.Workspace(v.r.ID)
	fmt.Fprintln(a.Out, dir)
	return filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.Out, "  %s\n", filepath.ToSlash(rel))
		return nil
	})
}

func (a *App) interviewHint(_ context.Context, v *visit, _ []string) error {
	if err := v.r.Allowed(); err != nil {
		return refuse(err)
	}
	number, text, ok := v.r.Hint(v.lab.Hints)
	if !ok {
		fmt.Fprintln(a.Out, "There are no more hints.")
		return nil
	}
	fmt.Fprintf(a.Out, "Hint %d of %d, recorded\n%s\n", number, len(v.lab.Hints), wrap(forInterview(text), "  "))
	return v.store.Save(v.r)
}

func (a *App) interviewPause(_ context.Context, v *visit, _ []string) error {
	if err := v.r.Pause(a.now()); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	running := ""
	if v.r.Runs() {
		running = " The system keeps running."
	}
	fmt.Fprintf(a.Out, "%s.%s `refault interview resume` starts the clock again.\n", capitalise(timeLeft(v.r)), running)
	return nil
}

func (a *App) interviewResume(ctx context.Context, v *visit, args []string) error {
	untimed := slices.Equal(args, []string{"--no-clock"})
	if len(args) > 0 && !untimed {
		return errors.New("usage: refault interview resume [--no-clock]")
	}
	if v.r.Clock.Over() && !untimed {
		return refuse(interview.ErrTimeOver)
	}
	// After a restart of the computer the containers are stopped.
	if v.r.Runs() {
		quiet := v.project(io.Discard)
		if err := quiet.Start(ctx); err != nil {
			var log strings.Builder
			quiet.Out = &log
			if err := quiet.Up(ctx); err != nil {
				return fmt.Errorf("the system did not start: %w\n%s", err, log.String())
			}
		}
	}
	if err := a.reload(v); err != nil {
		return err
	}
	if err := v.r.Resume(a.now(), untimed); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "%s.\n", capitalise(timeLeft(v.r)))
	a.printQuestion(v)
	return nil
}

func (a *App) interviewFinish(ctx context.Context, v *visit, _ []string) error {
	if err := v.r.Finish(a.now()); err != nil {
		return refuse(err)
	}
	if err := v.store.Save(v.r); err != nil {
		return err
	}
	switch {
	case v.r.Runs() && v.lab.Elevated:
		_ = v.project(io.Discard).Destroy(ctx) // The work is kept in its files.
	case v.r.Runs():
		_ = v.project(io.Discard).Stop(ctx) // The work and the data are kept.
	}
	fmt.Fprintf(a.Out, "Interview %d is finished. `refault interview report` shows how it went.\n", v.r.ID)
	return nil
}

func (a *App) interviewList(store interview.Store) error {
	list, err := store.List()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintln(a.Out, "No interviews yet. Start one with `refault interview`.")
		return nil
	}
	for _, r := range list {
		status, title := "open", ""
		if r.Finished != nil {
			status = "finished, no check run"
			if r.Checks != nil {
				status = fmt.Sprintf("finished, %d of %d checks passed", r.Checks.Passed(), len(r.Checks.Results))
			}
			// The title is only told once the interview is over.
			if l, err := a.find(r.Lab); r.Lab != "" && err == nil {
				title = "  " + l.Title
			}
		}
		path := ""
		if r.Role != "" {
			path = " (" + r.Role + " path)"
		}
		fmt.Fprintf(a.Out, "%d  %s  %s %s%s  %s%s\n", r.ID, r.Started.Format("2006-01-02"), r.Level, r.Round, path, status, title)
	}
	return nil
}

func (a *App) interviewDelete(ctx context.Context, store interview.Store, args []string) error {
	if len(args) == 0 || len(args) > 2 || (len(args) == 2 && args[1] != "--yes") {
		return errors.New("usage: refault interview delete <number> [--yes]")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return errors.New("usage: refault interview delete <number> [--yes]")
	}
	if _, err := store.Load(id); err != nil {
		return err
	}
	if len(args) == 1 && !a.confirm(fmt.Sprintf("This deletes interview %d: its answers, its report, its files and its lab data. Continue?", id)) {
		fmt.Fprintln(a.Out, "Nothing changed.")
		return nil
	}
	var log strings.Builder
	project := docker.Project{Name: store.Project(id), Dir: store.Workspace(id), Out: &log}
	if _, err := os.Stat(project.Dir); err == nil {
		if err := project.Remove(ctx); err != nil {
			return fmt.Errorf("its containers could not be removed, so nothing was deleted: %w\n%s", err, log.String())
		}
	}
	if err := store.Delete(id); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Interview %d is deleted.\n", id)
	return nil
}

func (a *App) interviewReport(store interview.Store, args []string) error {
	markdown, id := false, 0
	for _, arg := range args {
		if arg == "--markdown" {
			markdown = true
			continue
		}
		n, err := strconv.Atoi(arg)
		if err != nil {
			return errors.New("usage: refault interview report [number] [--markdown]")
		}
		id = n
	}
	var r *interview.Record
	if id == 0 {
		list, err := store.List()
		if err != nil {
			return err
		}
		for _, one := range list {
			if one.Finished != nil {
				r = one
			}
		}
		if r == nil {
			return errors.New("there is no finished interview yet")
		}
	} else {
		var err error
		if r, err = store.Load(id); err != nil {
			return err
		}
	}
	if r.Finished == nil {
		return errors.New("the report comes after the interview: `refault interview finish` first")
	}
	v, err := a.visitOf(store, r)
	if err != nil {
		return err
	}
	var story *interview.Story
	if v.content != nil {
		story = &v.content.Story
	}
	report, err := r.Report(v.set, story)
	if err != nil {
		return err
	}
	a.printReport(v, report, markdown)
	return nil
}

func (a *App) printReport(v *visit, report interview.Report, markdown bool) {
	r := v.r
	level, _ := interview.FindLevel(r.Level)
	round, _ := interview.FindRound(r.Round)
	h1, h2, item := "", "", "  "
	if markdown {
		h1, h2, item = "# ", "## ", "- "
	}
	// In Markdown, two spaces at the end keep the next line apart.
	br := ""
	if markdown {
		br = "  "
	}
	fmt.Fprintf(a.Out, "%sInterview report %d\n\n", h1, r.ID)
	fmt.Fprintf(a.Out, "%s, %s, %s.%s\n", level.Name, strings.ToLower(round.Name), r.Started.Format("2 January 2006"), br)
	if role, err := a.role(r.Role); r.Role != "" && err == nil {
		fmt.Fprintf(a.Out, "Path: %s.%s\n", role.Name, br)
	}
	if v.lab != nil {
		fmt.Fprintf(a.Out, "The lab was %q, from %s: %s%s\n", v.lab.Title, v.lab.Source.Name, v.lab.Source.URL, br)
	}
	used := fmt.Sprintf("Time used: %s of %s.", minutes(r.Clock.Used), minutes(r.Clock.Limit))
	if r.Clock.Untimed {
		used = fmt.Sprintf("Time used: %s. It went past the %s limit, and you carried on without the clock.", minutes(r.Clock.Used), minutes(r.Clock.Limit))
	}
	fmt.Fprintf(a.Out, "%s Pauses: %d. Hints: %d.\n", used, r.Pauses, r.Hints)

	fmt.Fprintf(a.Out, "\n%sMeasured by the checks\n\n", h2)
	if !r.Runs() {
		fmt.Fprintln(a.Out, "This round runs nothing, so nothing was measured.")
	} else if r.Checks == nil {
		fmt.Fprintln(a.Out, "The checks were not run, so nothing was measured.")
	} else {
		fmt.Fprintf(a.Out, "Last run, %s into the interview: %d of %d passed.\n\n", minutes(r.Checks.At), r.Checks.Passed(), len(r.Checks.Results))
		for _, result := range r.Checks.Results {
			mark := "FAIL"
			if result.Passed {
				mark = "PASS"
			}
			fmt.Fprintf(a.Out, "%s%s  %s\n", item, mark, result.Title)
		}
	}

	fmt.Fprintf(a.Out, "\n%sRated by you, against the written examples\n", h2)
	for _, row := range report.Rows {
		rating := row.Rating
		switch {
		case !row.Answered:
			rating = "not answered"
		case rating == "":
			rating = "not rated"
		}
		late := ""
		if row.Late {
			late = " (after the time ended)"
		}
		if markdown {
			fmt.Fprintf(a.Out, "\n### %s: %s%s\n\n%s\n", skillNames[row.Skill], rating, late, row.Prompt)
		} else {
			fmt.Fprintf(a.Out, "\n%s: %s%s\n%s\n", skillNames[row.Skill], rating, late, wrap(row.Prompt, "  "))
		}
		if row.Answered {
			if markdown {
				fmt.Fprintf(a.Out, "\n> %s\n", strings.ReplaceAll(row.Answer, "\n", "\n> "))
			} else {
				first, rest, more := strings.Cut(row.Answer, "\n")
				if more && rest != "" {
					first += " [...]"
				}
				fmt.Fprintf(a.Out, "  You wrote: %s\n", first)
			}
		}
		if row.NextStep != "" {
			if markdown {
				fmt.Fprintf(a.Out, "\nTo reach %s: %s\n", row.NextMark, row.NextStep)
			} else {
				fmt.Fprintf(a.Out, "%s\n", wrap("To reach "+row.NextMark+": "+row.NextStep, "  "))
			}
		}
	}
	fmt.Fprintf(a.Out, "\nChecks are measured. Ratings are your own. There is no total score, and none of this says\nwhether anyone would hire you.\n")

	if !r.Runs() && r.Round != "incident-story" {
		return
	}
	fmt.Fprintf(a.Out, "\n%sTell it as a story\n\n", h2)
	fmt.Fprintln(a.Out, "Turn this into a two-minute answer, and say plainly that it was a practice lab.")
	story := interview.Story{Saw: "In your own words.", Found: "In your own words.", Changed: "In your own words.", Next: "In your own words."}
	if report.Story != nil {
		story = *report.Story
	}
	fmt.Fprintln(a.Out)
	for _, part := range [][2]string{{"What people saw", story.Saw}, {"How you found it", story.Found},
		{"What you changed", story.Changed}, {"What you would do next", story.Next}} {
		if markdown {
			fmt.Fprintf(a.Out, "- **%s.** %s\n", part[0], part[1])
		} else {
			fmt.Fprintf(a.Out, "%s\n", wrap(part[0]+". "+part[1], "  "))
		}
	}
}

var guidePage = template.Must(template.New("guide").Funcs(template.FuncMap{"codeSpans": codeSpans}).Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>Interviewer guide: {{.Level}}, {{.Round}}</title>
<style>
body { font: 16px/1.5 system-ui, sans-serif; max-width: 44rem; margin: 2rem auto; padding: 0 1rem; color: #17242c }
h2 { border-top: 1px solid #c3ced2; padding-top: 1rem; margin-top: 2rem }
.warning { border: 2px solid #17242c; padding: .75rem 1rem; font-weight: 600 }
.mark { display: inline-block; margin-right: 1.5rem }
.notes { border-bottom: 1px solid #c3ced2; height: 2rem }
@media print { h2 { break-after: avoid } section { break-inside: avoid } }
</style>
<h1>Interviewer guide: {{.Level}}, {{.Round}}</h1>
<p class="warning">This page contains answers. Do not let the candidate read it.</p>
<h2>How to begin</h2>
<p>The candidate has {{.Minutes}} minutes. Read this aloud:</p>
<blockquote>{{.Opening}}</blockquote>
{{if .Runs}}<p>Ask them to think aloud. They work with <code>refault interview shell</code>, <code>logs</code> and <code>check</code>.</p>
<h2>What has to pass</h2>
<ul>{{range .Checks}}<li>{{.Title}}</li>{{end}}</ul>{{else if .Numbers}}<h2>Numbers to reason with</h2>
<p>Invented for this exercise. Give them when asked, or at the start.</p>
<ul>{{range .Numbers}}<li>{{.}}</li>{{end}}</ul>{{end}}
<h2>When to help</h2>
<p>Help when they ask, or when nothing new has happened for about five minutes. Asking for help is part of the job.</p>
{{if .Hints}}<p>Give these in order, one at a time. <code>refault interview hint</code> shows the next one and records it.</p>
<ol>{{range .Hints}}<li>{{codeSpans .}}</li>{{end}}</ol>{{end}}
<h2>Questions, in order</h2>
{{range $i, $q := .Questions}}<section>
<h3>{{$q.Prompt}}</h3>
<p>Then ask:</p><ul>{{range $q.FollowUps}}<li>{{.}}</li>{{end}}</ul>
<p><strong>Not yet.</strong> {{$q.Examples.NotYet}}</p>
<p><strong>Good.</strong> {{$q.Examples.Good}}</p>
<p><strong>Strong.</strong> {{$q.Examples.Strong}}</p>
{{if $q.AlsoAccept}}<p><strong>Also as good.</strong> {{range $q.AlsoAccept}}{{.}} {{end}}</p>{{end}}
{{with $q.Source}}<p>Source: <a href="{{.URL}}">{{.Name}}</a></p>{{end}}
<p><span class="mark">&#9744; Not yet</span><span class="mark">&#9744; Good</span><span class="mark">&#9744; Strong</span></p>
<div class="notes"></div>
</section>{{end}}
<p>There is no total score. Say what you heard, and one thing to try next time.</p>
</html>
`))

func (a *App) interviewGuide(v *visit) error {
	level, _ := interview.FindLevel(v.r.Level)
	round, _ := interview.FindRound(v.r.Round)
	path := filepath.Join(v.store.Dir(v.r.ID), "interviewer-guide.html")
	var hints []string
	if v.r.Runs() {
		for _, hint := range v.lab.Hints {
			hints = append(hints, forInterview(hint))
		}
	}
	var page strings.Builder
	err := guidePage.Execute(&page, map[string]any{
		"Level": level.Name, "Round": strings.ToLower(round.Name), "Minutes": round.Minutes,
		"Opening": v.set.Opening, "Checks": v.requiredChecks(), "Hints": hints, "Questions": v.set.Usable(),
		"Runs": v.r.Runs(), "Numbers": v.set.Numbers,
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(page.String()), 0o600); err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "Written to %s\nIt contains the answers. Give it to your friend, and do not open it yourself.\n", path)
	return nil
}

// codeSpans sets what a hint writes between backticks in the code face.
func codeSpans(text string) template.HTML {
	var out strings.Builder
	for i, part := range strings.Split(text, "`") {
		if i%2 == 1 {
			out.WriteString("<code>" + template.HTMLEscapeString(part) + "</code>")
		} else {
			out.WriteString(template.HTMLEscapeString(part))
		}
	}
	return template.HTML(out.String())
}

// forInterview points a lab's own commands at the interview's copy of the lab,
// so that nobody is sent to their own one.
func forInterview(text string) string {
	return strings.ReplaceAll(text, "`refault ", "`refault interview ")
}

func capitalise(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// wrap breaks text into lines of about 80 characters, each with the indent.
func wrap(text, indent string) string {
	var out strings.Builder
	width := 0
	for _, word := range strings.Fields(text) {
		switch {
		case width == 0:
			out.WriteString(indent)
			width = len(indent)
		case width+1+len(word) > 80:
			out.WriteString("\n" + indent)
			width = len(indent)
		default:
			out.WriteString(" ")
			width++
		}
		out.WriteString(word)
		width += len(word)
	}
	return out.String()
}
