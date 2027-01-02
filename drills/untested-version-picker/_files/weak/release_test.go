package release

import (
	"context"
	"errors"
	"testing"
)

// fake is a source that lists what the test gives it.
type fake struct {
	tags []string
	err  error
}

func (f fake) Tags(context.Context) ([]string, error) { return f.tags, f.err }

// newest runs Newest and says how the answer differs from the one wanted.
func newest(t *testing.T, source Source, options Options, want string, wantErr error) {
	t.Helper()
	got, err := Newest(context.Background(), source, options)
	if got != want || !errors.Is(err, wantErr) {
		t.Errorf("Newest(%v, %+v) = %q, %v; want %q, %v", source, options, got, err, want, wantErr)
	}
}

func TestPicksTheHigherMinorVersion(t *testing.T) {
	newest(t, fake{tags: []string{"v1.0.0", "v1.1.0"}}, Options{}, "v1.1.0", nil)
}

func TestLeavesCandidatesOut(t *testing.T) {
	newest(t, fake{tags: []string{"v1.0.0", "v2.0.0-rc.1"}}, Options{}, "v1.0.0", nil)
}

func TestNoTagsIsAnError(t *testing.T) {
	newest(t, fake{}, Options{}, "", ErrNoVersion)
}
