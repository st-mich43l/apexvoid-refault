// Package release picks the version that Brightloom's release job deploys.
package release

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Source lists the tags of a repository.
type Source interface {
	Tags(ctx context.Context) ([]string, error)
}

// Options says what may be chosen.
type Options struct {
	Candidates bool // Release candidates may be chosen too.
}

// ErrNoVersion means that no tag is a version that may be chosen.
var ErrNoVersion = errors.New("there is no version to choose")

type parsed struct {
	tag                 string
	major, minor, patch int
	candidate           int // 0 for a release.
}

// Newest returns the newest version among the source's tags.
func Newest(ctx context.Context, source Source, options Options) (string, error) {
	tags, err := source.Tags(ctx)
	if err != nil {
		return "", fmt.Errorf("tags: %w", err)
	}
	var found []parsed
	for _, tag := range tags {
		if p, ok := parse(tag); ok && (p.candidate == 0 || options.Candidates) {
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		return "", ErrNoVersion
	}
	slices.SortFunc(found, func(a, b parsed) int {
		return cmp.Or(
			cmp.Compare(a.major, b.major),
			cmp.Compare(a.minor, b.minor),
			cmp.Compare(a.patch, b.patch),
			cmp.Compare(finality(a), finality(b)),
			cmp.Compare(a.candidate, b.candidate),
		)
	})
	return found[len(found)-1].tag, nil
}

func finality(p parsed) int {
	if p.candidate == 0 {
		return 1
	}
	return 0
}

func parse(tag string) (parsed, bool) {
	rest, ok := strings.CutPrefix(tag, "v")
	if !ok {
		return parsed{}, false
	}
	core, suffix, hasSuffix := strings.Cut(rest, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return parsed{}, false
	}
	p := parsed{tag: tag}
	for i, into := range []*int{&p.major, &p.minor, &p.patch} {
		n, ok := whole(parts[i])
		if !ok {
			return parsed{}, false
		}
		*into = n
	}
	if hasSuffix {
		digits, isCandidate := strings.CutPrefix(suffix, "rc.")
		n, ok := whole(digits)
		if !isCandidate || !ok || n == 0 {
			return parsed{}, false
		}
		p.candidate = n
	}
	return p, true
}

// whole reads a number of at most nine digits with no leading zero.
func whole(text string) (int, bool) {
	if text == "" || len(text) > 9 || len(text) > 1 && text[0] == '0' || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	return n, err == nil
}
