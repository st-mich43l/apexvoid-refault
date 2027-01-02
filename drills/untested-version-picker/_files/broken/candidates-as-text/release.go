// Package release picks the version that Brightloom's release job deploys.
package release

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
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

var version = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-rc\.([1-9][0-9]{0,8}))?$`)

// Newest returns the newest version among the source's tags.
func Newest(ctx context.Context, source Source, options Options) (string, error) {
	tags, err := source.Tags(ctx)
	if err != nil {
		return "", fmt.Errorf("listing the tags: %w", err)
	}
	best, bestRank, bestText := "", []int(nil), ""
	for _, tag := range tags {
		m := version.FindStringSubmatch(tag)
		if m == nil || m[4] != "" && !options.Candidates {
			continue
		}
		candidate, text := 1, "" // A release comes after all its candidates.
		if m[4] != "" {
			candidate, text = 0, m[5]
		}
		rank := []int{number(m[1]), number(m[2]), number(m[3]), candidate}
		if order := slices.Compare(rank, bestRank); best == "" || order > 0 || order == 0 && text > bestText {
			best, bestRank, bestText = tag, rank, text
		}
	}
	if best == "" {
		return "", ErrNoVersion
	}
	return best, nil
}

// number reads digits that the pattern has already checked.
func number(digits string) int {
	n, _ := strconv.Atoi(digits)
	return n
}
