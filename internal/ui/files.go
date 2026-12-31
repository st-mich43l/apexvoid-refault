package ui

// The editor reaches regular files inside the active workspace, and nothing
// else. Everything goes through os.Root, which refuses a path or a link that
// leads out of the folder. That matters: a container of the lab can write into
// the workspace.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxFile  = 1 << 20 // Bytes in a file the editor opens or saves.
	maxFiles = 500
)

var (
	errBadPath  = errors.New("that is not a file of this lab")
	errTooLarge = errors.New("the file is larger than 1 MB, too large for this editor")
	errNotText  = errors.New("the file is not text")
	errChanged  = errors.New("the file changed on disk after you opened it")
)

// listFiles names the regular files of the workspace.
func listFiles(dir string) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var files []string
	err = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			if name == "." {
				return err
			}
			return nil // A folder of a container's user may be closed to us.
		case d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules"):
			return fs.SkipDir
		case d.Type().IsRegular() && len(files) < maxFiles:
			files = append(files, name)
		}
		return nil
	})
	slices.Sort(files)
	return files, err
}

// openRoot opens the workspace after checking that name is a plain relative path.
func openRoot(dir, name string) (*os.Root, string, error) {
	if !fs.ValidPath(name) || name == "." || strings.ContainsRune(name, '\\') || strings.ContainsRune(name, 0) {
		return nil, "", errBadPath
	}
	root, err := os.OpenRoot(dir)
	return root, filepath.FromSlash(name), err
}

func hash(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// read returns a regular file of at most maxFile bytes.
func read(root *os.Root, name string) ([]byte, error) {
	// Before opening: opening a pipe would wait for ever.
	info, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errBadPath
	}
	if info.Size() > maxFile {
		return nil, errTooLarge
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	content, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && len(content) > maxFile {
		err = errTooLarge
	}
	return content, err
}

type file struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Hash    string `json:"hash"` // Of the content, to notice a change on disk.
}

func readFile(dir, name string) (file, error) {
	root, local, err := openRoot(dir, name)
	if err != nil {
		return file{}, err
	}
	defer root.Close()
	content, err := read(root, local)
	if err != nil {
		return file{}, err
	}
	if !utf8.Valid(content) || strings.ContainsRune(string(content), 0) {
		return file{}, errNotText
	}
	return file{name, string(content), hash(content)}, nil
}

// writeFile saves content, unless the file on disk is not the one the learner
// opened. base is the hash of that one, empty for a new file. force keeps the
// learner's version whatever is on disk.
func writeFile(dir, name, content, base string, force bool) (string, error) {
	if len(content) > maxFile {
		return "", errTooLarge
	}
	root, local, err := openRoot(dir, name)
	if err != nil {
		return "", err
	}
	defer root.Close()
	current, err := read(root, local)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if base != "" && !force {
			return "", errChanged // It was deleted.
		}
	case err != nil:
		return "", err
	case !force && hash(current) != base:
		return "", errChanged
	}
	// Writing into the file, not replacing it, keeps its mode: scripts stay
	// executable.
	f, err := root.OpenFile(local, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return hash([]byte(content)), err
}
