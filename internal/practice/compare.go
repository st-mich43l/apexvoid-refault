package practice

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

// File sets one of the learner's files beside the reference.
type File struct {
	Name, Why        string
	Yours, Reference string
	Missing          bool // The learner's workspace has no such file.
}

// Compare reads each file of the reference fix and the learner's version of it
// from dir. A link that leads out of dir is refused.
func (s Session) Compare(dir string) ([]File, error) {
	return CompareFiles(dir, s.Lab.Solution, s.Lab.ReferenceFile)
}

// CompareFiles sets the files of dir beside a reference.
func CompareFiles(dir string, changes []lab.Change, reference func(name string) (string, error)) ([]File, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	var files []File
	for _, change := range changes {
		f := File{Name: change.File, Why: change.Why}
		if f.Reference, err = reference(change.File); err != nil {
			return nil, err
		}
		file, err := root.Open(filepath.FromSlash(change.File))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			f.Missing = true
		case err != nil:
			return nil, err
		default:
			b, err := io.ReadAll(file)
			file.Close()
			if err != nil {
				return nil, err
			}
			f.Yours = string(b)
		}
		files = append(files, f)
	}
	return files, nil
}

// ShowSolution records that the learner saw the reference fix.
func (s Session) ShowSolution() { s.Progress.SolutionShown = true }
