package release

import (
	"context"
	"errors"
	"io"
	"testing"
)

type listed []string

func (l listed) Tags(context.Context) ([]string, error) { return l, nil }

type broken struct{}

func (broken) Tags(context.Context) ([]string, error) { return []string{"v9.9.9"}, io.ErrUnexpectedEOF }

func TestWhichTagIsChosen(t *testing.T) {
	cases := []struct {
		name       string
		tags       listed
		candidates bool
		want       string
	}{
		{"patch as a number", listed{"v4.4.12", "v4.4.5"}, false, "v4.4.12"},
		{"minor as a number", listed{"v4.30.0", "v4.4.0"}, false, "v4.30.0"},
		{"major as a number", listed{"v12.0.0", "v8.1.1"}, false, "v12.0.0"},
		{"release over candidate", listed{"v5.0.0", "v5.0.0-rc.7"}, true, "v5.0.0"},
		{"candidate of a newer version", listed{"v5.0.0", "v5.0.1-rc.1"}, true, "v5.0.1-rc.1"},
		{"candidate left out", listed{"v5.0.0", "v5.0.1-rc.1"}, false, "v5.0.0"},
		{"twelfth candidate", listed{"v6.0.0-rc.12", "v6.0.0-rc.3"}, true, "v6.0.0-rc.12"},
		{"no v", listed{"7.0.0", "v0.1.0"}, false, "v0.1.0"},
		{"more behind", listed{"v7.0.0+build", "v0.1.0"}, true, "v0.1.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Newest(context.Background(), c.tags, Options{Candidates: c.candidates})
			if err != nil || got != c.want {
				t.Fatalf("%v: got %q, %v; want %q", c.tags, got, err, c.want)
			}
		})
	}
}

func TestWhenThereIsNoAnswer(t *testing.T) {
	got, err := Newest(context.Background(), listed{"nightly"}, Options{})
	if got != "" || !errors.Is(err, ErrNoVersion) {
		t.Fatalf("nothing to choose: got %q, %v", got, err)
	}
	got, err = Newest(context.Background(), broken{}, Options{})
	if got != "" || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("no listing: got %q, %v", got, err)
	}
}
