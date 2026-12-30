package interview

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	refault "github.com/st-mich43l/apexvoid-refault"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

func roles(t *testing.T) ([]Role, []*lab.Lab) {
	t.Helper()
	labs, err := lab.LoadAll(refault.Labs)
	if err != nil {
		t.Fatal(err)
	}
	all, err := LoadRoles(refault.Interviews, labs)
	if err != nil {
		t.Fatal(err)
	}
	return all, labs
}

func TestRolePaths(t *testing.T) {
	all, labs := roles(t)
	var ids []string
	for _, r := range all {
		ids = append(ids, r.ID)
		if r.Thin() != (r.ID == "voice") {
			t.Errorf("%s has %d labs: thin is %v", r.ID, len(r.Labs), r.Thin())
		}
		// A path has something to interview about.
		material := 0
		for _, id := range r.Labs {
			i := slices.IndexFunc(labs, func(l *lab.Lab) bool { return l.ID == id })
			content, err := Load(labs[i])
			if err != nil {
				t.Fatal(err)
			}
			if content.Set("troubleshooting", "mid") != nil {
				material++
			}
		}
		if material == 0 {
			t.Errorf("no lab of %s has interview material", r.ID)
		}
	}
	if want := []string{"devops", "sre", "platform", "voice", "architect"}; !slices.Equal(ids, want) {
		t.Errorf("roles are %v, want %v", ids, want)
	}
}

// docs/roles.md says what each path covers, so it has to list the same labs.
func TestTheRoleDocumentListsEveryPath(t *testing.T) {
	text, err := os.ReadFile("../../docs/roles.md")
	if err != nil {
		t.Fatal(err)
	}
	all, _ := roles(t)
	sections := strings.Split(string(text), "\n## ")[1:]
	if len(sections) != len(all) {
		t.Fatalf("%d sections for %d roles", len(sections), len(all))
	}
	for i, r := range all {
		if !strings.HasPrefix(sections[i], r.Name+" (`"+r.ID+"`)") {
			t.Errorf("section %d is not about %s", i+1, r.Name)
		}
		var listed []string
		for _, line := range strings.Split(sections[i], "\n") {
			if id, ok := strings.CutPrefix(line, "| `"); ok {
				listed = append(listed, id[:strings.Index(id, "`")])
			}
		}
		if !slices.Equal(listed, r.Labs) {
			t.Errorf("%s lists %v, and the path is %v", r.ID, listed, r.Labs)
		}
		if !strings.Contains(sections[i], "**Covered:**") || !strings.Contains(sections[i], "**Missing:**") {
			t.Errorf("%s needs what is covered and what is missing", r.ID)
		}
	}
}

func TestRoleRules(t *testing.T) {
	labs := []*lab.Lab{{ID: "a"}, {ID: "b"}}
	load := func(text string) error {
		_, err := LoadRoles(fstest.MapFS{"interviews/roles.json": {Data: []byte(text)}}, labs)
		return err
	}
	good := `[{"id":"x","name":"X","why":"Because.","rounds":["systems"],"labs":["a","b"]}]`
	if err := load(good); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"unknown lab":   strings.Replace(good, `"b"`, `"c"`, 1),
		"lab twice":     strings.Replace(good, `"b"`, `"a"`, 1),
		"unknown round": strings.Replace(good, "systems", "quiz", 1),
		"no reason":     strings.Replace(good, "Because.", "", 1),
		"no labs":       strings.Replace(good, `["a","b"]`, `[]`, 1),
		"unknown field": strings.Replace(good, `"why"`, `"because"`, 1),
	} {
		if load(text) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestTheLeastPractisedRoundComesFirst(t *testing.T) {
	role := Role{ID: "x", Rounds: []string{"troubleshooting", "design-review", "systems"}}
	list := []*Record{
		{Role: "x", Level: "mid", Round: "troubleshooting"},
		{Role: "y", Level: "mid", Round: "design-review"},
		{Role: "x", Level: "senior", Round: "design-review"},
	}
	if got, want := RoundsToTry(role, "mid", list), []string{"design-review", "systems", "troubleshooting"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
