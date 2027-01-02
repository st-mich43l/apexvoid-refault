package drill

// The learner's files, and the copy of them that a check mounts. Nothing but
// that copy is ever given to a container.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// What a check copies of the learner's folder is limited, so that a mistake,
// such as a virtual environment in it, is reported and not copied.
const (
	maxFiles = 100
	maxBytes = 1 << 20
)

// goMod is the module of every Go drill. The engine writes it, because a folder
// with a go.mod cannot be embedded in the program.
const goMod = "module drill\n\ngo 1.25\n"

// Unpack writes the drill's files for the learner to dir. A file that is there
// already is kept.
func (d *Drill) Unpack(dir string) error {
	files := map[string][]byte{}
	var err error
	if d.Kind != KindArchitecture { // A design is changed with commands, not in files.
		if files, err = d.folder("start"); err != nil {
			return err
		}
	}
	task, err := d.Task()
	if err != nil {
		return err
	}
	files["TASK.md"] = []byte("# " + d.Title + "\n\n" + task)
	if d.Language == "go" {
		files["go.mod"] = []byte(goMod)
	}
	for name, content := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.Write(content)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}

// skipped are folders that hold nothing of the learner's program.
var skipped = []string{"__pycache__", "venv", "node_modules", "vendor"}

// learnerFiles reads the source files of the learner's folder, never through a
// link. The tests of a code drill are left out: a check brings its own. Those of
// a testing drill are the learner's work.
func (d *Drill) learnerFiles(dir string) (map[string][]byte, error) {
	language := languages[d.Language]
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files := map[string][]byte{}
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := path.Base(name)
		if entry.IsDir() {
			if name != "." && (strings.HasPrefix(base, ".") || slices.Contains(skipped, base)) {
				return fs.SkipDir
			}
			return nil
		}
		if path.Ext(base) != language.extension || strings.HasPrefix(base, ".") ||
			d.Kind != KindTesting && language.isTest(base) {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file. A check copies regular files only", name)
		}
		if len(files) == maxFiles {
			return fmt.Errorf("the folder has more than %d source files", maxFiles)
		}
		f, err := root.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		content, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
		if err == nil && len(content) > maxBytes {
			err = fmt.Errorf("%s is larger than 1 MB", name)
		}
		files[name] = content
		return err
	})
	return files, err
}

// withTests adds the tests of a code drill to a program. They win over a file of
// the same name.
func (d *Drill) withTests(program map[string][]byte) (map[string][]byte, error) {
	language := languages[d.Language]
	start, err := d.folder("start")
	if err != nil {
		return nil, err
	}
	checks, err := d.folder("checks")
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for name, content := range program {
		files[name] = content
	}
	for name, content := range start {
		if language.isTest(path.Base(name)) {
			files[name] = content
		}
	}
	for name, content := range checks {
		files[name] = content
	}
	return files, nil
}

// assemble writes what a check mounts.
func (d *Drill) assemble(dir string, program map[string][]byte) error {
	files := maps.Clone(program)
	if d.Language == "go" {
		files["go.mod"] = []byte(goMod)
	}
	files[".refault"] = nil // The check reads it first, to know the mount works.

	// The container's user is not the owner of these files, so everything is
	// readable by all, whatever the umask. The folder above keeps others out.
	for name, content := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return err
		}
		if err := os.Chmod(target, 0o644); err != nil {
			return err
		}
	}
	return filepath.WalkDir(dir, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		return os.Chmod(p, 0o755)
	})
}
