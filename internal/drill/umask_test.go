//go:build unix

package drill

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// An image keeps the modes of the files it is built from, and a box runs them as
// a user that does not own them.
func TestAnImageCanBeReadWhateverTheUmask(t *testing.T) {
	defer syscall.Umask(syscall.Umask(0o077))
	for language := range languages {
		dir := t.TempDir()
		if err := buildContext(dir, language); err != nil {
			t.Fatal(err)
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) < 2 {
			t.Fatalf("%s: %v %v", language, files, err)
		}
		for _, f := range files {
			info, err := os.Stat(filepath.Join(dir, f.Name()))
			if err != nil || info.Mode().Perm() != 0o644 {
				t.Errorf("%s/%s: %v %v", language, f.Name(), info.Mode(), err)
			}
		}
	}
}
