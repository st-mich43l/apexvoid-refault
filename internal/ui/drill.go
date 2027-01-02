package ui

// The drills of `refault ui`. Marking and progress are those of `refault drill`,
// through internal/drill, so that the browser and a terminal see one state. As
// for labs, what leaves the server is chosen here, field by field: a hint once it
// is taken, and the reference and the broken versions only through solution.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/drill"
	"github.com/st-mich43l/apexvoid-refault/internal/drill/model"
	"github.com/st-mich43l/apexvoid-refault/internal/runner"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

func (s *Server) drillRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/drills", s.getDrills)
	mux.HandleFunc("GET /api/drill", s.getDrill)
	mux.HandleFunc("GET /api/drill/files", s.getDrillFiles)
	mux.HandleFunc("GET /api/drill/file", s.getDrillFile)
	mux.HandleFunc("PUT /api/drill/file", s.putDrillFile)
	mux.HandleFunc("POST /api/drill/start", s.drillAction(s.drillStart))
	mux.HandleFunc("POST /api/drill/check", s.drillAction(s.drillCheck))
	mux.HandleFunc("POST /api/drill/cancel", s.drillCancel)
	mux.HandleFunc("POST /api/drill/hint", s.drillAction(s.drillHint))
	mux.HandleFunc("POST /api/drill/solution", s.drillAction(s.drillSolution))
	mux.HandleFunc("POST /api/drill/reset", s.drillAction(s.drillReset))
	mux.HandleFunc("POST /api/drill/change", s.drillAction(s.drillChange))
	mux.HandleFunc("POST /api/drill/explain", s.drillAction(s.drillExplain))
	mux.HandleFunc("POST /api/drill/undo", s.drillAction(s.drillUndo))
}

type drillSummary struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	Kind     string `json:"kind"`
	Language string `json:"language"`
	Level    string `json:"level"`
	Minutes  int    `json:"minutes"`
	Progress string `json:"progress"`
	Passed   bool   `json:"passed"`
	Started  bool   `json:"started"`
}

func summariseDrill(d *drill.Drill, p *state.Progress) drillSummary {
	s := drillSummary{ID: d.ID, Title: d.Title, Summary: d.Summary, Kind: d.Kind, Language: d.LanguageName(),
		Level: d.Level, Minutes: d.Minutes, Started: p != nil}
	s.Progress, s.Passed = described(p)
	return s
}

func (s *Server) getDrills(w http.ResponseWriter, _ *http.Request) {
	list := []drillSummary{}
	for _, d := range s.drills.Drills {
		p, err := s.drills.Progress(d.ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
		list = append(list, summariseDrill(d, p))
	}
	reply(w, http.StatusOK, map[string]any{"drills": list})
}

type drillCase struct {
	Title   string       `json:"title"`
	Example bool         `json:"example"`
	Status  drill.Status `json:"status"`
	Message string       `json:"message"`
}

type missed struct {
	Area   string `json:"area"`
	Caught bool   `json:"caught"`
	Note   string `json:"note"`
}

type testsChecked struct {
	Tests    int         `json:"tests"`
	None     string      `json:"none"`
	Rejected []drillCase `json:"rejected"`
	Own      bool        `json:"own"`
	Unstable []string    `json:"unstable"`
	Broken   []missed    `json:"broken"`
	Changed  []string    `json:"changed"`
}

type drillChecked struct {
	Passed  bool          `json:"passed"`
	Build   string        `json:"build"`
	Limit   string        `json:"limit"`
	Cases   []drillCase   `json:"cases"`
	Testing *testsChecked `json:"testing"`
	attempt time.Time     // When the drill was started: a reset makes it stale.
}

func cases(results []drill.CaseResult) []drillCase {
	list := []drillCase{}
	for _, c := range results {
		list = append(list, drillCase{c.Title, c.Example, c.Status, c.Message})
	}
	return list
}

func drillResult(result drill.Result) *drillChecked {
	c := &drillChecked{Passed: result.Passed, Build: result.Build, Limit: result.Limit(), Cases: cases(result.Cases)}
	if t := result.Testing; t != nil {
		c.Limit = strings.Replace(c.Limit, "your program", "your tests", 1)
		c.Testing = &testsChecked{Tests: t.Tests, None: t.None, Rejected: cases(t.Rejected), Own: t.Own,
			Unstable: append([]string{}, t.Unstable...), Broken: []missed{}, Changed: append([]string{}, t.Changed...)}
		// Not the name of a broken version, which would tell what was changed.
		for _, b := range t.Broken {
			c.Testing.Broken = append(c.Testing.Broken, missed{b.Area, b.Caught, b.Note})
		}
	}
	return c
}

type drillView struct {
	drillSummary
	Task          string        `json:"task"`
	Workspace     string        `json:"workspace"`
	Edit          []string      `json:"edit"`
	Ready         bool          `json:"ready"` // The image to check it with is built.
	Hints         []string      `json:"hints"` // The ones taken.
	HintsTotal    int           `json:"hintsTotal"`
	Outcome       string        `json:"outcome"`
	SolutionShown bool          `json:"solutionShown"`
	LastCheck     *drillChecked `json:"lastCheck"`
	// Of an architecture drill.
	Design  json.RawMessage `json:"design,omitempty"`
	Choices []state.Choice  `json:"choices"`
}

func (s *Server) view(ctx context.Context, d *drill.Drill) (drillView, error) {
	p, err := s.drills.Progress(d.ID)
	if err != nil {
		return drillView{}, err
	}
	v := drillView{drillSummary: summariseDrill(d, p), Edit: append([]string{}, d.Edit...), Ready: true,
		Hints: []string{}, HintsTotal: len(d.Hints), Choices: []state.Choice{}}
	if v.Task, err = d.Task(); err != nil {
		return v, err
	}
	if d.Kind == drill.KindArchitecture {
		if v.Design, err = d.DesignJSON(); err != nil {
			return v, err
		}
		choices, err := s.drills.Choices(d.ID)
		if err != nil {
			return v, err
		}
		v.Choices = append(v.Choices, choices...)
	}
	if p == nil {
		return v, nil
	}
	v.Hints = d.Hints[:min(p.HintsUsed, len(d.Hints))]
	v.Outcome, v.SolutionShown = p.Outcome, p.SolutionShown
	if d.Kind != drill.KindArchitecture {
		v.Workspace = s.drills.Workspace(d.ID)
		// Without Docker the page still shows the drill, and a check says why not.
		if tag, err := drill.Image(d.Language); err == nil {
			if has, err := docker.HasImage(ctx, tag); err == nil {
				v.Ready = has
			}
		}
	}
	s.mu.Lock()
	if last := s.lastDrill[d.ID]; last != nil && last.attempt.Equal(p.StartedAt) {
		v.LastCheck = last
	}
	s.mu.Unlock()
	return v, nil
}

func (s *Server) find(w http.ResponseWriter, id string) (*drill.Drill, bool) {
	d, err := s.drills.Find(id)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return nil, false
	}
	return d, true
}

func (s *Server) getDrill(w http.ResponseWriter, r *http.Request) {
	d, ok := s.find(w, r.URL.Query().Get("id"))
	if !ok {
		return
	}
	v, err := s.view(r.Context(), d)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	reply(w, http.StatusOK, v)
}

// drillRequest is what an action on a drill may say.
type drillRequest struct {
	ID, Change, Because string
	Confirm             bool
}

func (s *Server) drillAction(act func(http.ResponseWriter, *http.Request, *drill.Drill, drillRequest)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in drillRequest
		if !body(w, r, &in) {
			return
		}
		if d, ok := s.find(w, in.ID); ok {
			act(w, r, d, in)
		}
	}
}

// drillFailure replies with what a rule of internal/drill refused.
func drillFailure(w http.ResponseWriter, err error) {
	var needs *drill.NeedsError
	switch {
	case errors.Is(err, drill.ErrUnknownChange):
		fail(w, http.StatusNotFound, err)
	case errors.Is(err, drill.ErrNotStarted):
		fail(w, http.StatusConflict, errors.New("the drill is not started"))
	case errors.Is(err, drill.ErrChosen), errors.Is(err, drill.ErrNotChosen), errors.As(err, &needs):
		fail(w, http.StatusConflict, err)
	case errors.Is(err, drill.ErrNoReason):
		fail(w, http.StatusConflict, errors.New("say what each change gives up before a check"))
	default:
		fail(w, http.StatusInternalServerError, err)
	}
}

// runDrill starts a long action on a drill and replies with it.
func (s *Server) runDrill(w http.ResponseWriter, kind string, d *drill.Drill, work func(context.Context, io.Writer) error) {
	j, err := s.jobs.start(s.ctx, kind, "", d.ID, 512, func(ctx context.Context, j *job) error { return work(ctx, j) })
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	reply(w, http.StatusAccepted, map[string]any{"job": j.view()})
}

// drillStart writes the drill's files, keeping those already there, and builds
// its image if this computer does not have it: the one step that downloads.
func (s *Server) drillStart(w http.ResponseWriter, _ *http.Request, d *drill.Drill, _ drillRequest) {
	if d.Kind == drill.KindArchitecture {
		if err := s.drills.Start(d); err != nil {
			drillFailure(w, err)
			return
		}
		reply(w, http.StatusOK, struct{}{})
		return
	}
	s.runDrill(w, "start", d, func(ctx context.Context, out io.Writer) error {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		err := drill.Prepare(ctx, d, out, func() {
			fmt.Fprintln(out, "Building the image for this drill. This needs the network, and happens once.")
		})
		if err != nil {
			return err
		}
		return s.drills.Start(d)
	})
}

// started starts a design on the first thing done with it: it has no files to
// write and no image to build, so there is nothing to ask the learner first.
func (s *Server) started(d *drill.Drill) error {
	p, err := s.drills.Progress(d.ID)
	if err != nil || p != nil {
		return err
	}
	if d.Kind != drill.KindArchitecture {
		return drill.ErrNotStarted
	}
	return s.drills.Start(d)
}

type judged struct {
	Made      []string        `json:"made"` // The changes that were judged.
	Spent     int             `json:"spent"`
	Budget    int             `json:"budget"`
	Scenarios []model.Outcome `json:"scenarios"`
	Passed    bool            `json:"passed"`
}

func (s *Server) drillCheck(w http.ResponseWriter, r *http.Request, d *drill.Drill, _ drillRequest) {
	if err := s.started(d); err != nil {
		drillFailure(w, err)
		return
	}
	if d.Kind == drill.KindArchitecture { // Worked out at once: nothing runs.
		choices, err := s.drills.Choices(d.ID)
		if err != nil {
			drillFailure(w, err)
			return
		}
		result, _, err := s.drills.Check(r.Context(), d)
		if err != nil {
			drillFailure(w, err)
			return
		}
		made := []string{}
		for _, c := range choices {
			made = append(made, c.ID)
		}
		reply(w, http.StatusOK, judged{made, result.Design.Spent, result.Design.Budget, result.Design.Scenarios, result.Passed})
		return
	}
	s.runDrill(w, "check", d, func(ctx context.Context, out io.Writer) error {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		p, err := s.drills.Progress(d.ID)
		if err != nil || p == nil {
			return errors.Join(err, drill.ErrNotStarted)
		}
		fmt.Fprintf(out, "Checking %s...\n", d.ID)
		if d.Kind == drill.KindTesting {
			fmt.Fprintf(out, "Your tests run on the correct versions, then on each of %d broken ones.\n", len(d.Broken))
		}
		result, _, err := s.drills.Check(ctx, d)
		if errors.Is(err, drill.ErrNoImage) {
			return errors.New("the image for this drill is not built. Build it, then check again; your files are kept")
		}
		if err != nil {
			return err
		}
		last := drillResult(result)
		last.attempt = p.StartedAt
		s.mu.Lock()
		s.lastDrill[d.ID] = last
		s.mu.Unlock()
		return nil
	})
}

func (s *Server) drillCancel(w http.ResponseWriter, r *http.Request) {
	if !body(w, r, &struct{}{}) {
		return
	}
	if !s.jobs.cancel() {
		fail(w, http.StatusConflict, errors.New("no drill check is running"))
		return
	}
	reply(w, http.StatusOK, struct{}{})
}

func (s *Server) drillHint(w http.ResponseWriter, _ *http.Request, d *drill.Drill, _ drillRequest) {
	err := s.started(d)
	if err == nil {
		hint, more, hintErr := s.drills.Hint(d)
		if err = hintErr; err == nil {
			reply(w, http.StatusOK, map[string]any{"more": more, "number": hint.Number, "total": hint.Total, "text": hint.Text})
			return
		}
	}
	drillFailure(w, err)
}

type brokenVersion struct {
	Area    string `json:"area"`
	Why     string `json:"why"`
	File    string `json:"file"`
	Correct string `json:"correct"`
	Broken  string `json:"broken"`
}

func (s *Server) drillSolution(w http.ResponseWriter, _ *http.Request, d *drill.Drill, in drillRequest) {
	if err := s.started(d); err != nil {
		drillFailure(w, err)
		return
	}
	p, err := s.drills.Progress(d.ID)
	if err != nil || p == nil {
		drillFailure(w, errors.Join(err, drill.ErrNotStarted))
		return
	}
	if p.PassedAt == nil && !p.SolutionShown && !in.Confirm {
		reply(w, http.StatusConflict, failure{Error: "seeing the reference needs a confirmation", Confirm: runner.ConfirmSolution})
		return
	}
	compared, passed, err := s.drills.Compare(d)
	if err != nil {
		drillFailure(w, err)
		return
	}
	if d.Kind == drill.KindArchitecture {
		reply(w, http.StatusOK, map[string]any{"reference": d.Answer.Reference, "why": d.Answer.Why})
		return
	}
	files := []comparedFile{}
	for _, f := range compared {
		files = append(files, comparedFile{f.Name, f.Why, f.Yours, f.Reference, f.Missing})
	}
	broken := []brokenVersion{}
	if d.Kind == drill.KindTesting {
		versions, err := d.BrokenVersions()
		if err != nil {
			drillFailure(w, err)
			return
		}
		for _, v := range versions {
			broken = append(broken, brokenVersion{v.Area, v.Why, v.File, v.Correct, v.Broken})
		}
	}
	reply(w, http.StatusOK, map[string]any{"passed": passed, "files": files, "broken": broken})
}

func (s *Server) drillReset(w http.ResponseWriter, _ *http.Request, d *drill.Drill, in drillRequest) {
	p, err := s.drills.Progress(d.ID)
	if err != nil || p == nil {
		drillFailure(w, errors.Join(err, drill.ErrNotStarted))
		return
	}
	if !in.Confirm {
		question := fmt.Sprintf("This deletes your edits in %s and your result for this drill. Continue?", s.drills.Workspace(d.ID))
		if d.Kind == drill.KindArchitecture {
			question = "This deletes your changes to the design and your result for this drill. Continue?"
		}
		reply(w, http.StatusConflict, failure{Error: "resetting needs a confirmation", Confirm: question})
		return
	}
	if s.jobs.on(d.ID) {
		fail(w, http.StatusConflict, errors.New("wait until this drill's check has finished, or cancel it"))
		return
	}
	if err := s.drills.Reset(d); err != nil {
		drillFailure(w, err)
		return
	}
	s.mu.Lock()
	delete(s.lastDrill, d.ID)
	s.mu.Unlock()
	reply(w, http.StatusOK, struct{}{})
}

// onDesign applies one change to a design's choices and replies with them.
func (s *Server) onDesign(w http.ResponseWriter, d *drill.Drill, apply func() error) {
	if d.Kind != drill.KindArchitecture {
		fail(w, http.StatusConflict, errors.New("only an architecture drill has a design to change"))
		return
	}
	err := s.started(d)
	if err == nil {
		err = apply()
	}
	var choices []state.Choice
	if err == nil {
		choices, err = s.drills.Choices(d.ID)
	}
	if err != nil {
		drillFailure(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"choices": append([]state.Choice{}, choices...)})
}

func (s *Server) drillChange(w http.ResponseWriter, _ *http.Request, d *drill.Drill, in drillRequest) {
	s.onDesign(w, d, func() error { return s.drills.Choose(d, in.Change) })
}

func (s *Server) drillExplain(w http.ResponseWriter, _ *http.Request, d *drill.Drill, in drillRequest) {
	s.onDesign(w, d, func() error {
		if len(in.Because) > 2000 {
			in.Because = strings.ToValidUTF8(in.Because[:2000], "")
		}
		return s.drills.Explain(d, in.Change, in.Because)
	})
}

func (s *Server) drillUndo(w http.ResponseWriter, _ *http.Request, d *drill.Drill, in drillRequest) {
	s.onDesign(w, d, func() error {
		_, err := s.drills.Undo(d, in.Change)
		return err
	})
}

// drillDir is the folder of a drill named in a request, which must be started.
func (s *Server) drillDir(w http.ResponseWriter, id string) (string, bool) {
	d, ok := s.find(w, id)
	if !ok {
		return "", false
	}
	p, err := s.drills.Progress(d.ID)
	if err == nil && (p == nil || d.Kind == drill.KindArchitecture) {
		err = errors.New("the drill has no files yet")
	}
	if err != nil {
		fail(w, http.StatusConflict, err)
		return "", false
	}
	return s.drills.Workspace(d.ID), true
}

func (s *Server) getDrillFiles(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.drillDir(w, r.URL.Query().Get("id"))
	if !ok {
		return
	}
	files, err := listFiles(dir)
	if errors.Is(err, fs.ErrNotExist) {
		files, err = []string{}, nil
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	// Running the tests by hand leaves caches, which are not the learner's work.
	files = slices.DeleteFunc(files, func(name string) bool {
		return strings.HasPrefix(name, ".") || strings.Contains(name, "/.") || strings.Contains("/"+name, "/__pycache__/")
	})
	reply(w, http.StatusOK, map[string]any{"files": append([]string{}, files...)})
}

func drillFileFailure(w http.ResponseWriter, err error) {
	for _, known := range []error{errChanged, errTooLarge, errNotText, fs.ErrNotExist, os.ErrPermission} {
		if errors.Is(err, known) {
			fileFailure(w, err)
			return
		}
	}
	fail(w, http.StatusBadRequest, errors.New("that is not a file of this drill"))
}

func (s *Server) getDrillFile(w http.ResponseWriter, r *http.Request) {
	dir, ok := s.drillDir(w, r.URL.Query().Get("id"))
	if !ok {
		return
	}
	found, err := readFile(dir, r.URL.Query().Get("path"))
	if err != nil {
		drillFileFailure(w, err)
		return
	}
	reply(w, http.StatusOK, found)
}

func (s *Server) putDrillFile(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID, Path, Content, Base string
		Force                   bool
	}
	if !body(w, r, &in) {
		return
	}
	dir, ok := s.drillDir(w, in.ID)
	if !ok {
		return
	}
	s.saved.Lock()
	defer s.saved.Unlock()
	saved, err := writeFile(dir, in.Path, in.Content, in.Base, in.Force)
	if err != nil {
		drillFileFailure(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"hash": saved})
}
