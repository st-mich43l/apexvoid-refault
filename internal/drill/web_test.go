package drill

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/st-mich43l/apexvoid-refault/internal/drill/model"
	"github.com/st-mich43l/apexvoid-refault/internal/practice"
	"github.com/st-mich43l/apexvoid-refault/internal/state"
)

// The website has its own copy of the model, in web/src/drill/model.ts, and of
// the rules of a drill's result, in web/src/drill/rules.ts. Both are tested
// against testdata/web.json, which this test writes:
//
//	go test ./internal/drill -run TheWebsiteModel -update
var update = flag.Bool("update", false, "write testdata/web.json again")

type webDesign struct {
	Name   string `json:"name"`
	Design string `json:"design"` // The file, from the repository's root.
	// Scenarios are tried beyond the design's own, so that more rules are.
	Extra []model.Scenario `json:"extra,omitempty"`
	// Sets has one sum for each set of changes that can be made, in the order
	// of the bits of a number, the first change of the design being the lowest.
	Sets []string `json:"sets"`
	// Start is what the design as given comes to, to read when a sum differs.
	Start []model.Outcome `json:"start"`
}

type webSession struct {
	Name    string   `json:"name"`
	Steps   []string `json:"steps"` // hint, solution, pass.
	Hints   int      `json:"hints"` // How many there are.
	Used    int      `json:"used"`
	Outcome string   `json:"outcome"`
}

// sum is FNV-1a over the characters, which the website can work out too.
func sum(outcomes []model.Outcome) string {
	var text []string
	for _, o := range outcomes {
		line := fmt.Sprintf("%t %t %t", o.Works, o.Lost, o.Twice)
		for _, s := range o.Steps {
			line += fmt.Sprintf("|%d %s", s.Rule, s.Text)
		}
		text = append(text, line)
	}
	h := fnv.New32a()
	for _, r := range strings.Join(text, "\n") {
		if r > 127 {
			panic("the sums are over ASCII, and this is not: " + string(r))
		}
		h.Write([]byte{byte(r)})
	}
	return fmt.Sprintf("%08x", h.Sum32())
}

func sets(d *model.Design, scenarios []model.Scenario) (sums []string) {
	for mask := range 1 << len(d.Changes) {
		var chosen []string
		for i, c := range d.Changes {
			if mask&(1<<i) != 0 {
				chosen = append(chosen, c.ID)
			}
		}
		needs := func(c model.Change) bool {
			return slices.Contains(chosen, c.ID) && slices.ContainsFunc(c.Needs, func(n string) bool { return !slices.Contains(chosen, n) })
		}
		if slices.ContainsFunc(d.Changes, needs) {
			continue
		}
		var outcomes []model.Outcome
		for _, s := range scenarios {
			outcomes = append(outcomes, d.Evaluate(chosen, s))
		}
		sums = append(sums, sum(outcomes))
	}
	return sums
}

func sessions() []webSession {
	all := []webSession{
		{Name: "without help", Steps: []string{"pass"}},
		{Name: "after a hint", Steps: []string{"hint", "pass"}},
		{Name: "after every hint, and one more asked for", Steps: []string{"hint", "hint", "hint", "pass"}},
		{Name: "after the example", Steps: []string{"hint", "solution", "pass"}},
		{Name: "help after a pass changes nothing", Steps: []string{"pass", "hint", "solution", "pass"}},
		{Name: "not passed", Steps: []string{"hint", "solution"}},
	}
	for i := range all {
		one, p := &all[i], &state.Progress{}
		one.Hints = 2
		for _, step := range one.Steps {
			switch step {
			case "hint":
				practice.NextHint(p, make([]string, one.Hints))
			case "solution":
				p.SolutionShown = true
			case "pass":
				practice.RecordPass(p, time.Unix(1, 0))
			}
		}
		one.Used, one.Outcome = p.HintsUsed, p.Outcome
	}
	return all
}

func TestTheWebsiteModel(t *testing.T) {
	shared := struct {
		Designs  []webDesign  `json:"designs"`
		Sessions []webSession `json:"sessions"`
	}{Sessions: sessions()}

	add := func(name, file string, design *model.Design, extra []model.Scenario) {
		scenarios := append(slices.Clone(design.Scenarios), extra...)
		one := webDesign{Name: name, Design: file, Extra: extra, Sets: sets(design, scenarios)}
		for _, s := range scenarios {
			one.Start = append(one.Start, design.Evaluate(nil, s))
		}
		shared.Designs = append(shared.Designs, one)
	}

	const smallFile = "internal/drill/model/testdata/small.json"
	raw, err := os.ReadFile("model/testdata/small.json")
	if err != nil {
		t.Fatal(err)
	}
	var small model.Design
	if err := json.Unmarshal(raw, &small); err != nil {
		t.Fatal(err)
	}
	var extra []model.Scenario
	for i, events := range [][]model.Event{
		{{Traffic: 1}},
		{{Traffic: 3}},
		{{Lose: "b"}, {Traffic: 2}},
		{{Lose: "a"}, {Lose: "b"}},
		{{Slow: "mail", Seconds: 2.5}},
		{{Slow: "mail", Seconds: 3.5}},
		{{Slow: "mail", Seconds: 0.5}},
		{{Dies: "web"}},
		{{Lose: "b"}},
		{{Dies: "post"}, {Down: "mail"}},
	} {
		extra = append(extra, model.Scenario{ID: fmt.Sprintf("extra-%d", i), Title: "extra", Events: events})
	}
	add("small", smallFile, &small, extra)
	for _, d := range drills(t) {
		if d.Kind == KindArchitecture {
			add(d.ID, "drills/"+d.ID+"/design.json", d.Design, nil)
		}
	}

	var written bytes.Buffer
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(shared); err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("testdata/web.json", written.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := os.ReadFile("testdata/web.json")
	if err != nil {
		t.Fatal(err)
	}
	// A checkout on Windows may have other line ends.
	if !bytes.Equal(bytes.ReplaceAll(saved, []byte("\r\n"), []byte("\n")), written.Bytes()) {
		t.Error("testdata/web.json is out of date. After a change to the model or a design, write it again with -update, and change web/src/drill/model.ts to match.")
	}
}
