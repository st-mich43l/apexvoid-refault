package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"slices"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/runner"
)

const logLines = 200

func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", s.getState)
	mux.HandleFunc("GET /api/docker", s.getDocker)
	mux.HandleFunc("GET /api/job", s.getJob)
	mux.HandleFunc("GET /api/lab", s.getLab)
	mux.HandleFunc("GET /api/logs", s.getLogs)
	mux.HandleFunc("GET /api/files", s.getFiles)
	mux.HandleFunc("GET /api/file", s.getFile)
	mux.HandleFunc("PUT /api/file", s.putFile)
	mux.HandleFunc("GET /api/terminal", s.terminal)
	mux.HandleFunc("POST /api/start", s.start)
	mux.HandleFunc("POST /api/stop", s.stop)
	mux.HandleFunc("POST /api/reset", s.reset)
	mux.HandleFunc("POST /api/check", s.check)
	mux.HandleFunc("POST /api/predict", s.predict)
	mux.HandleFunc("POST /api/hint", s.hint)
	mux.HandleFunc("POST /api/answer", s.answer)
	mux.HandleFunc("POST /api/reveal", s.reveal)
	mux.HandleFunc("POST /api/solution", s.solution)
	s.drillRoutes(mux)
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type failure struct {
	Error   string   `json:"error"`
	Consent string   `json:"consent,omitempty"` // What to agree to, to go on.
	Confirm string   `json:"confirm,omitempty"` // What to confirm, to go on.
	Changed bool     `json:"changed,omitempty"` // The file changed on disk.
	Problem *problem `json:"problem,omitempty"`
}

func fail(w http.ResponseWriter, status int, err error) {
	reply(w, status, failure{Error: err.Error()})
}

// body reads a JSON request. A form, which another site could send, is refused
// by its type as well as by its Origin.
func body(w http.ResponseWriter, r *http.Request, into any) bool {
	if kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); kind != "application/json" {
		fail(w, http.StatusUnsupportedMediaType, errors.New("send JSON"))
		return false
	}
	// A file of maxFile bytes may grow sixfold when written as JSON.
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*maxFile+4096)).Decode(into)
	var large *http.MaxBytesError
	switch {
	case errors.As(err, &large):
		fail(w, http.StatusRequestEntityTooLarge, errTooLarge)
	case err != nil && !errors.Is(err, io.EOF):
		fail(w, http.StatusBadRequest, errors.New("that request could not be read"))
	default:
		return true
	}
	return false
}

// current is the active lab, or the reply saying that there is none.
func (s *Server) current(w http.ResponseWriter) (*lab.Lab, bool) {
	l, err := s.active()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return nil, false
	}
	return l, true
}

func (s *Server) getState(w http.ResponseWriter, _ *http.Request) {
	saved, err := s.runner(nil).State()
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	labs := []summary{}
	for _, l := range s.labs {
		labs = append(labs, summarise(l, saved.Labs[l.ID]))
	}
	active := ""
	if l, err := s.active(); err == nil {
		active = l.ID
	}
	reply(w, http.StatusOK, map[string]any{"labs": labs, "active": active, "job": s.jobs.last().view()})
}

func (s *Server) getDocker(w http.ResponseWriter, r *http.Request) {
	var found *problem
	if err := docker.Preflight(r.Context()); err != nil {
		if found = classify(err.Error(), 0, true); found == nil {
			found = &problem{"docker", "Docker does not work", err.Error()}
		}
	}
	reply(w, http.StatusOK, map[string]any{"problem": found})
}

func (s *Server) getJob(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, map[string]any{"job": s.jobs.last().view()})
}

func (s *Server) getLab(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok {
		return
	}
	session, err := s.runner(nil).Session(l)
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	v := view(session)
	if v.Brief, err = l.Text("BRIEF.md"); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	project := s.runner(nil).Project(l)
	v.Workspace = project.Dir
	// Without Docker, the page still shows the lab.
	if services, err := project.Services(r.Context()); err == nil {
		v.Services = services
	}
	if running, err := project.Running(r.Context()); err == nil {
		v.Running = running
	}
	s.mu.Lock()
	v.LastCheck = s.last[l.ID]
	s.mu.Unlock()
	reply(w, http.StatusOK, v)
}

// run starts a long action and replies with it.
func (s *Server) run(w http.ResponseWriter, kind string, l *lab.Lab, work func(context.Context, *runner.Runner, io.Writer) error) {
	j, err := s.jobs.start(s.ctx, kind, l.ID, "", l.Memory, func(ctx context.Context, j *job) error {
		return work(ctx, s.runner(j), j)
	})
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	reply(w, http.StatusAccepted, map[string]any{"job": j.view()})
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Lab   string
		Agree bool
	}
	if !body(w, r, &in) {
		return
	}
	run := s.runner(nil)
	l, err := run.Find(in.Lab)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	needed, err := run.NeedsConsent(l)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if needed {
		// The same words as the command line, and nothing starts before a yes.
		if !in.Agree {
			reply(w, http.StatusConflict, failure{Error: "this lab asks for your consent", Consent: runner.Consent("This lab")})
			return
		}
		if err := run.Agree(l); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	s.run(w, "start", l, func(ctx context.Context, run *runner.Runner, out io.Writer) error {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		return run.Start(ctx, l)
	})
}

func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok || !body(w, r, &struct{}{}) {
		return
	}
	s.run(w, "stop", l, func(ctx context.Context, run *runner.Runner, out io.Writer) error {
		removed, err := run.Stop(ctx, l)
		if err != nil {
			return err
		}
		if removed {
			fmt.Fprintln(out, "Stopped. The containers and their data are removed, and your files are kept.")
		} else {
			fmt.Fprintln(out, "Stopped. Your work is kept.")
		}
		return nil
	})
}

func (s *Server) reset(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct{ Confirm bool }
	if !ok || !body(w, r, &in) {
		return
	}
	run := s.runner(nil)
	if !in.Confirm {
		reply(w, http.StatusConflict, failure{Error: "resetting needs a confirmation", Confirm: runner.ConfirmReset(run.Workspace(l.ID))})
		return
	}
	s.run(w, "reset", l, func(ctx context.Context, run *runner.Runner, out io.Writer) error {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		if err := run.Reset(ctx, l); err != nil {
			return err
		}
		s.mu.Lock()
		delete(s.last, l.ID)
		s.mu.Unlock()
		return run.Start(ctx, l)
	})
}

func (s *Server) check(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok || !body(w, r, &struct{}{}) {
		return
	}
	s.run(w, "check", l, func(ctx context.Context, run *runner.Runner, out io.Writer) error {
		if err := docker.Preflight(ctx); err != nil {
			return err
		}
		result, err := run.Check(ctx, l)
		if err != nil {
			return err
		}
		last := &checked{Results: []check{}, Failed: result.Failed}
		for _, one := range result.Results {
			last.Results = append(last.Results, check{one.ID, one.Title, one.Passed, one.Output})
		}
		s.mu.Lock()
		s.last[l.ID] = last
		s.mu.Unlock()
		if result.Failed > 0 {
			fmt.Fprintf(out, "\n%d of %d checks failed.\n", result.Failed, len(l.Checks))
		} else {
			fmt.Fprintln(out, "\nAll checks passed.")
		}
		return nil
	})
}

func (s *Server) predict(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct{ Text string }
	if !ok || !body(w, r, &in) {
		return
	}
	if err := s.runner(nil).Predict(l, in.Text); err != nil {
		rule(w, err)
		return
	}
	reply(w, http.StatusOK, struct{}{})
}

func (s *Server) hint(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok || !body(w, r, &struct{}{}) {
		return
	}
	hint, more, err := s.runner(nil).NextHint(l)
	if err != nil {
		rule(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"more": more, "number": hint.Number, "total": hint.Total, "text": hint.Text})
}

// waits refuses to read a value from the lab while an action may be changing it.
func (s *Server) waits(w http.ResponseWriter, l *lab.Lab) bool {
	kind, busy := s.jobs.busy()
	if !busy {
		return false
	}
	if session, err := s.runner(nil).Session(l); err == nil && !session.PendingProbes() {
		return false
	}
	fail(w, http.StatusConflict, fmt.Errorf("wait until the %s has finished", kind))
	return true
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct{ ID, Value string }
	if !ok || !body(w, r, &in) || s.waits(w, l) {
		return
	}
	mark, err := s.runner(nil).Answer(r.Context(), l, in.ID, in.Value)
	if err != nil {
		rule(w, err)
		return
	}
	if !mark.Correct && mark.Feedback == "" {
		mark.Feedback = "That does not match what your lab shows. Look again."
	}
	reply(w, http.StatusOK, map[string]any{"correct": mark.Correct, "explanation": mark.Explanation, "feedback": mark.Feedback})
}

func (s *Server) reveal(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct{ ID string }
	if !ok || !body(w, r, &in) || s.waits(w, l) {
		return
	}
	shown, err := s.runner(nil).Reveal(r.Context(), l, in.ID)
	if err != nil {
		rule(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"answer": shown.Answer, "explanation": shown.Explanation})
}

// rule replies with what a rule of internal/practice refused.
func rule(w http.ResponseWriter, err error) {
	var probe *practice.ProbeError
	switch {
	case errors.Is(err, practice.ErrUnknownQuestion):
		fail(w, http.StatusNotFound, err)
	case errors.Is(err, practice.ErrLocked), errors.Is(err, practice.ErrNeedsPrediction):
		fail(w, http.StatusConflict, err)
	case errors.Is(err, practice.ErrEmpty), errors.Is(err, practice.ErrNotAnOption):
		fail(w, http.StatusBadRequest, err)
	case errors.As(err, &probe):
		fail(w, http.StatusBadGateway, fmt.Errorf("%w. Is the lab running?", err))
	default:
		fail(w, http.StatusInternalServerError, err)
	}
}

type comparedFile struct {
	Name      string `json:"name"`
	Why       string `json:"why"`
	Yours     string `json:"yours"`
	Reference string `json:"reference"`
	Missing   bool   `json:"missing"`
}

func (s *Server) solution(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct{ Confirm bool }
	if !ok || !body(w, r, &in) {
		return
	}
	run := s.runner(nil)
	session, err := run.Session(l)
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	if !session.Passed() && !session.Progress.SolutionShown && !in.Confirm {
		reply(w, http.StatusConflict, failure{Error: "seeing the reference needs a confirmation", Confirm: runner.ConfirmSolution})
		return
	}
	compared, err := run.Compare(l)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	files := []comparedFile{}
	for _, f := range compared.Files {
		files = append(files, comparedFile{f.Name, f.Why, f.Yours, f.Reference, f.Missing})
	}
	reply(w, http.StatusOK, map[string]any{"passed": compared.Passed, "files": files, "postmortem": compared.Postmortem})
}

func (s *Server) getLogs(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok {
		return
	}
	project := s.runner(nil).Project(l)
	var only []string
	if service := r.URL.Query().Get("service"); service != "" {
		// The name becomes an argument of docker, so it must be one of the lab's.
		services, err := project.Services(r.Context())
		if err != nil {
			fail(w, http.StatusBadGateway, err)
			return
		}
		if !slices.Contains(services, service) {
			fail(w, http.StatusNotFound, errors.New("the active lab has no such service"))
			return
		}
		only = []string{service}
	}
	logs, err := project.RecentLogs(r.Context(), logLines, only...)
	if err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"logs": logs, "lines": logLines})
}

func (s *Server) getFiles(w http.ResponseWriter, _ *http.Request) {
	l, ok := s.current(w)
	if !ok {
		return
	}
	files, err := listFiles(s.runner(nil).Workspace(l.ID))
	if errors.Is(err, fs.ErrNotExist) {
		files, err = []string{}, nil
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"files": files})
}

func fileFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errChanged):
		reply(w, http.StatusConflict, failure{Error: err.Error(), Changed: true})
	case errors.Is(err, errTooLarge):
		fail(w, http.StatusRequestEntityTooLarge, err)
	case errors.Is(err, errNotText):
		fail(w, http.StatusUnsupportedMediaType, err)
	case errors.Is(err, fs.ErrNotExist):
		fail(w, http.StatusNotFound, errors.New("there is no such file"))
	case errors.Is(err, os.ErrPermission):
		fail(w, http.StatusForbidden, errors.New("you may not read or write that file; a container of the lab may own it"))
	default:
		// Among others, a path or a link that leads out of the workspace.
		fail(w, http.StatusBadRequest, errBadPath)
	}
}

func (s *Server) getFile(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	if !ok {
		return
	}
	found, err := readFile(s.runner(nil).Workspace(l.ID), r.URL.Query().Get("path"))
	if err != nil {
		fileFailure(w, err)
		return
	}
	reply(w, http.StatusOK, found)
}

func (s *Server) putFile(w http.ResponseWriter, r *http.Request) {
	l, ok := s.current(w)
	var in struct {
		Path, Content, Base string
		Force               bool
	}
	if !ok || !body(w, r, &in) {
		return
	}
	s.saved.Lock()
	defer s.saved.Unlock()
	saved, err := writeFile(s.runner(nil).Workspace(l.ID), in.Path, in.Content, in.Base, in.Force)
	if err != nil {
		fileFailure(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"hash": saved})
}
