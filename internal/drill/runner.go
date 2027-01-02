package drill

// What an interface does with a drill. Nothing here touches the active lab, its
// files or its progress.

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/docker"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

//go:embed images
var images embed.FS

var (
	ErrUnknownDrill = errors.New("there is no drill with that name")
	ErrNoDrill      = errors.New("no drill is started")
	ErrNotStarted   = errors.New("the drill is not started")
	// ErrNoImage means that the drill's image is not built. A check never builds
	// it, because nothing is downloaded while a check runs.
	ErrNoImage = errors.New("the drill's image is not built")
)

type Runner struct {
	Drills []*Drill
	Home   string

	// box runs one box. Tests set it.
	box func(context.Context, docker.Box) (docker.Ran, error)
}

func (r *Runner) Find(id string) (*Drill, error) {
	for _, d := range r.Drills {
		if d.ID == id {
			return d, nil
		}
	}
	return nil, ErrUnknownDrill
}

// Current is the drill with that id, or the last one started when id is empty.
func (r *Runner) Current(id string) (*Drill, error) {
	if id == "" {
		saved, err := state.LoadDrills(r.Home)
		if err != nil {
			return nil, err
		}
		if id = saved.Last; id == "" {
			return nil, ErrNoDrill
		}
	}
	return r.Find(id)
}

// Workspace is the folder with the learner's files of a drill.
func (r *Runner) Workspace(id string) string { return filepath.Join(r.Home, "drills", id) }

// Progress is nil for a drill that is not started.
func (r *Runner) Progress(id string) (*state.Progress, error) {
	saved, err := state.LoadDrills(r.Home)
	if err != nil {
		return nil, err
	}
	return saved.Drills[id], nil
}

// change changes the progress of a started drill.
func (r *Runner) change(d *Drill, edit func(*state.Progress)) (progress *state.Progress, err error) {
	err = state.UpdateDrills(r.Home, func(s *state.Drills) error {
		if progress = s.Drills[d.ID]; progress == nil {
			return ErrNotStarted
		}
		edit(progress)
		return nil
	})
	return progress, err
}

// Image is the name of the image a language's drills run in. It changes when its
// files do, so that an old image is not mistaken for the new one.
func Image(language string) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(images, path.Join("images", language), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		b, err := images.ReadFile(name)
		fmt.Fprintf(sum, "%s %d\n%s", name, len(b), b)
		return err
	})
	return "refault-drill-" + language + ":" + hex.EncodeToString(sum.Sum(nil))[:12], err
}

// Prepare builds the image of a drill if this computer does not have it. It is
// the only step that needs the network. wait is called before a build.
func Prepare(ctx context.Context, d *Drill, out io.Writer, wait func()) error {
	tag, err := Image(d.Language)
	if err != nil {
		return err
	}
	if has, err := docker.HasImage(ctx, tag); has || err != nil {
		return err
	}
	wait()
	dir, err := os.MkdirTemp("", "refault-image-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := buildContext(dir, d.Language); err != nil {
		return err
	}
	return docker.Build(ctx, tag, dir, out)
}

// buildContext writes the files a language's image is built from. An image keeps
// their modes, and the box's user must be able to read them, whatever the umask.
func buildContext(dir, language string) error {
	files, err := images.ReadDir(path.Join("images", language))
	if err != nil {
		return err
	}
	for _, f := range files {
		b, err := images.ReadFile(path.Join("images", language, f.Name()))
		if err != nil {
			return err
		}
		target := filepath.Join(dir, f.Name())
		if err := os.WriteFile(target, b, 0o644); err != nil {
			return err
		}
		if err := os.Chmod(target, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Start writes the drill's files, keeping those already there, and makes it the
// last one started. It needs no Docker: Prepare does.
func (r *Runner) Start(d *Drill) error {
	if err := d.Unpack(r.Workspace(d.ID)); err != nil {
		return err
	}
	return state.UpdateDrills(r.Home, func(s *state.Drills) error {
		if s.Drills[d.ID] == nil {
			s.Drills[d.ID] = &state.Progress{StartedAt: time.Now().UTC()}
		}
		s.Last = d.ID
		return nil
	})
}

// Check marks the learner's files and records the first pass. The progress it
// returns is the one saved afterwards.
func (r *Runner) Check(ctx context.Context, d *Drill) (Result, *state.Progress, error) {
	progress, err := r.Progress(d.ID)
	if err != nil {
		return Result{}, nil, err
	}
	if progress == nil {
		return Result{}, nil, ErrNotStarted
	}
	result, err := r.result(ctx, d)
	if err != nil || !result.Passed {
		return result, progress, err
	}
	attempt := progress.StartedAt
	progress, err = r.change(d, func(p *state.Progress) {
		// Not if the drill was reset while the check ran: these were other files.
		if p.StartedAt.Equal(attempt) {
			practice.RecordPass(p, time.Now().UTC())
		}
	})
	return result, progress, err
}

// result marks what the learner has made.
func (r *Runner) result(ctx context.Context, d *Drill) (Result, error) {
	if d.Kind == KindArchitecture {
		choices, err := r.Choices(d.ID)
		if err == nil && slices.ContainsFunc(choices, func(c state.Choice) bool { return c.Because == "" }) {
			err = ErrNoReason
		}
		if err != nil {
			return Result{}, err
		}
		return d.judge(chosen(choices)), nil
	}
	program, err := d.learnerFiles(r.Workspace(d.ID))
	if errors.Is(err, fs.ErrNotExist) {
		return Result{}, ErrNotStarted // The folder is gone. Start writes it again.
	}
	if err != nil {
		return Result{}, err
	}
	if d.Kind == KindTesting {
		return r.markTests(ctx, d, program)
	}
	return r.mark(ctx, d, program)
}

// mark runs the tests of a code drill against a program.
func (r *Runner) mark(ctx context.Context, d *Drill, program map[string][]byte) (Result, error) {
	box, err := r.boxes(ctx, d)
	if err != nil {
		return Result{}, err
	}
	files, err := d.withTests(program)
	if err != nil {
		return Result{}, err
	}
	ran, err := box(ctx, files, 0)
	if err != nil {
		return Result{}, err
	}
	return read(d.Cases, ran)
}

// boxes returns what runs some files of a drill: each time in a new box that
// sees a copy of them, and nothing else of this computer. A limit of zero is the
// time a box may take.
func (r *Runner) boxes(ctx context.Context, d *Drill) (func(context.Context, map[string][]byte, time.Duration) (docker.Ran, error), error) {
	tag, err := Image(d.Language)
	if err != nil {
		return nil, err
	}
	run := r.box
	if run == nil {
		if has, err := docker.HasImage(ctx, tag); err != nil {
			return nil, err
		} else if !has {
			return nil, ErrNoImage
		}
		run = func(ctx context.Context, b docker.Box) (docker.Ran, error) { return b.Run(ctx) }
	}
	return func(ctx context.Context, files map[string][]byte, limit time.Duration) (docker.Ran, error) {
		private, err := os.MkdirTemp("", "refault-drill-") // Closed to other users.
		if err != nil {
			return docker.Ran{}, err
		}
		defer os.RemoveAll(private)
		work := filepath.Join(private, "work")
		if err := os.Mkdir(work, 0o755); err != nil {
			return docker.Ran{}, err
		}
		if err := d.assemble(work, files); err != nil {
			return docker.Ran{}, err
		}
		return run(ctx, docker.Box{Image: tag, Dir: work, Time: limit})
	}, nil
}

// Hint returns the next hint, or false when all have been shown. A drill asks
// for no prediction first.
func (r *Runner) Hint(d *Drill) (hint practice.Hint, ok bool, err error) {
	_, err = r.change(d, func(p *state.Progress) { hint, ok = practice.NextHint(p, d.Hints) })
	return hint, ok, err
}

// Compare records that the reference was shown, and sets it beside the
// learner's files. Before a pass the caller asks the learner to confirm.
func (r *Runner) Compare(d *Drill) (files []practice.File, passed bool, err error) {
	progress, err := r.Progress(d.ID)
	if err != nil {
		return nil, false, err
	}
	if progress == nil {
		return nil, false, ErrNotStarted
	}
	if files, err = practice.CompareFiles(r.Workspace(d.ID), d.Solution, d.Reference); err != nil {
		return nil, false, err
	}
	_, err = r.change(d, func(p *state.Progress) { p.SolutionShown = true })
	return files, progress.PassedAt != nil, err
}

// Reset deletes the learner's files and progress and writes the starting files
// again.
func (r *Runner) Reset(d *Drill) error {
	if err := os.RemoveAll(r.Workspace(d.ID)); err != nil {
		return err
	}
	err := state.UpdateDrills(r.Home, func(s *state.Drills) error {
		delete(s.Drills, d.ID)
		delete(s.Designs, d.ID)
		return nil
	})
	if err != nil {
		return err
	}
	return r.Start(d)
}
