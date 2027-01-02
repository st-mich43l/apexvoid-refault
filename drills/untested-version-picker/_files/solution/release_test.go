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

var withCandidates = Options{Candidates: true}

func TestNumbersAreComparedAsNumbers(t *testing.T) {
	newest(t, fake{tags: []string{"v1.9.0", "v1.10.0", "v1.2.0"}}, Options{}, "v1.10.0", nil)
	newest(t, fake{tags: []string{"v10.0.0", "v9.0.0"}}, Options{}, "v10.0.0", nil)
	newest(t, fake{tags: []string{"v1.0.9", "v1.0.10"}}, Options{}, "v1.0.10", nil)
}

func TestAReleaseIsNewerThanItsCandidates(t *testing.T) {
	newest(t, fake{tags: []string{"v2.0.0-rc.2", "v2.0.0", "v2.0.0-rc.1"}}, withCandidates, "v2.0.0", nil)
}

func TestCandidatesCountOnlyWhenAsked(t *testing.T) {
	source := fake{tags: []string{"v1.0.0", "v1.1.0-rc.1"}}
	newest(t, source, Options{}, "v1.0.0", nil)
	newest(t, source, withCandidates, "v1.1.0-rc.1", nil)
}

func TestCandidatesAreOrderedByNumber(t *testing.T) {
	newest(t, fake{tags: []string{"v3.0.0-rc.9", "v3.0.0-rc.10"}}, withCandidates, "v3.0.0-rc.10", nil)
}

func TestOtherTagsAreIgnored(t *testing.T) {
	for _, other := range []string{"latest", "2.0.0", "v2.0", "v2.0.0.1", "v2.0.0-beta", "v02.0.0", "v2.0.0-rc.0", "v2.0.0-rc.1-old"} {
		newest(t, fake{tags: []string{other, "v1.0.0"}}, withCandidates, "v1.0.0", nil)
	}
}

func TestNoVersionIsAnError(t *testing.T) {
	newest(t, fake{}, Options{}, "", ErrNoVersion)
	newest(t, fake{tags: []string{"latest", "v1.0.0-rc.1"}}, Options{}, "", ErrNoVersion)
}

func TestAListingErrorIsReturned(t *testing.T) {
	gone := errors.New("the repository is unreachable")
	newest(t, fake{err: gone}, Options{}, "", gone)
}
