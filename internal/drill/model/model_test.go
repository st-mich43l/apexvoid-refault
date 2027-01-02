package model

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// small is a design that uses every part of the model, and no drill's.
const small = `{
 "zones": [{"id":"a","name":"Zone A"},{"id":"b","name":"Zone B"}],
 "entry": "web", "request": "Sending", "patience": 4, "load": 10,
 "components": [
  {"id":"web","name":"Web","kind":"service","copies":["a","b"],"capacity":10},
  {"id":"db","name":"Store","kind":"database","copies":["a","b"],"failover":"automatic","replication":"async"},
  {"id":"mail","name":"Mailer","kind":"external"}
 ],
 "connections": [
  {"from":"web","to":"db","waits":true,"timeout":1,"safe":true},
  {"from":"web","to":"mail","waits":true,"timeout":3}
 ],
 "work": [{"target":"db","name":"saving it"},{"target":"mail","name":"sending the letter"}],
 "requirements": ["r"], "budget": 5,
 "changes": [
  {"id":"later","text":"later","cost":1,"update":[{"to":"mail","waits":false}]},
  {"id":"again","text":"again","cost":1,"update":[{"from":"web","to":"mail","retries":1}]},
  {"id":"manual","text":"manual","cost":0,"set":[{"id":"db","failover":"manual"}]},
  {"id":"sync","text":"sync","cost":1,"set":[{"id":"db","replication":"sync"}]},
  {"id":"outbox","text":"outbox","cost":2,"add":[{"id":"post","name":"Poster","kind":"service","copies":["b"]}],
   "connect":[{"from":"db","to":"post","ack":"before"},{"from":"post","to":"mail","waits":true,"timeout":1}],
   "disconnect":[{"from":"web","to":"mail"}]},
  {"id":"after","text":"after","cost":1,"needs":["outbox"],"update":[{"to":"post","ack":"after"}]},
  {"id":"key","text":"key","cost":1,"update":[{"to":"mail","safe":true}]}
 ],
 "scenarios": [
  {"id":"one","title":"one","events":[{"lose":"a"}]},
  {"id":"two","title":"two","events":[{"down":"mail"}]},
  {"id":"three","title":"three","events":[{"dies":"post"}]},
  {"id":"four","title":"four","events":[{"twice":"post"}]}
 ]
}`

func design(t *testing.T) *Design {
	t.Helper()
	var d Design
	if err := json.Unmarshal([]byte(small), &d); err != nil {
		t.Fatal(err)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return &d
}

func TestTheRules(t *testing.T) {
	d := design(t)
	lose, down := []Event{{Lose: "a"}}, []Event{{Down: "mail"}}
	slow := func(s float64) []Event { return []Event{{Slow: "mail", Seconds: s}} }
	dies, twice := []Event{{Dies: "post"}}, []Event{{Twice: "post"}}
	for name, c := range map[string]struct {
		chosen             []string
		events             []Event
		works, lost, again bool
		says               string
		rule               int
	}{
		"nothing happens":                {nil, []Event{{Traffic: 1}}, true, false, false, "Nothing is lost", 0},
		"a lost copy in charge":          {nil, lose, true, true, false, "moves to its copy in Zone B", 2},
		"asynchronous copies lag":        {nil, lose, true, true, false, "newest writes had not reached", 3},
		"manual failover":                {[]string{"manual"}, lose, false, false, false, "until somebody acts", 2},
		"no second copy to confirm":      {[]string{"sync"}, lose, false, false, false, "Writes wait", 3},
		"waiting on what is down":        {nil, down, false, false, false, "which is down", 4},
		"held too long":                  {[]string{"again"}, slow(2.5), true, false, false, "Nothing is lost", 0},
		"past the time limit":            {nil, slow(3.5), false, false, false, "gives up on Mailer after 3 seconds, once", 4},
		"tried again, done twice":        {[]string{"again"}, slow(3.5), false, false, true, "2 times over", 4},
		"too much traffic":               {nil, []Event{{Traffic: 3}}, false, false, false, "gets 30", 8},
		"half the copies gone":           {nil, []Event{{Lose: "b"}, {Traffic: 2}}, false, false, false, "takes 10 requests", 8},
		"answered first, then down":      {[]string{"later"}, down, true, true, false, "nothing keeps sending the letter", 5},
		"kept in the store":              {[]string{"outbox", "after"}, down, true, false, false, "tried again later", 6},
		"given up by the worker":         {[]string{"outbox"}, down, true, true, false, "already acknowledged", 6},
		"a worker dies, done too soon":   {[]string{"outbox"}, dies, true, true, false, "nobody has it", 6},
		"a worker dies, delivered again": {[]string{"outbox", "after"}, dies, true, false, true, "asked again and cannot tell", 7},
		"delivered twice":                {[]string{"outbox"}, twice, true, false, true, "happens twice", 7},
		"a repeat that is safe":          {[]string{"outbox", "key"}, twice, true, false, false, "does nothing more", 7},
		"an event for what is not there": {nil, twice, true, false, false, "There is no poster", 0},
	} {
		got := d.Evaluate(c.chosen, Scenario{Events: c.events})
		said := slices.ContainsFunc(got.Steps, func(s Step) bool { return strings.Contains(s.Text, c.says) && s.Rule == c.rule })
		if got.Works != c.works || got.Lost != c.lost || got.Twice != c.again || !said {
			t.Errorf("%s: works %v lost %v twice %v, want %q (rule %d) in %+v", name, got.Works, got.Lost, got.Twice, c.says, c.rule, got.Steps)
		}
	}
}

func TestTwoRoutesDoTheWorkTwice(t *testing.T) {
	d := design(t)
	d.Changes[4].Disconnect = nil // The outbox beside the direct call.
	got := d.Evaluate([]string{"outbox"}, Scenario{Events: []Event{{Traffic: 1}}})
	if !got.Twice || !slices.ContainsFunc(got.Steps, func(s Step) bool { return strings.Contains(s.Text, "Two routes lead to Mailer") }) {
		t.Fatalf("%+v", got)
	}
	if got := d.Evaluate([]string{"outbox", "key"}, Scenario{}); got.Twice {
		t.Fatalf("a safe repeat: %+v", got)
	}
}

func TestChanges(t *testing.T) {
	d := design(t)
	if got := d.Without([]string{"later", "outbox", "after"}, "outbox"); !slices.Equal(got, []string{"later"}) {
		t.Errorf("what needs a change goes with it: %v", got)
	}
	// The order in which they were made changes nothing, and the design is untouched.
	x, y := d.Apply([]string{"after", "key", "outbox"}), d.Apply([]string{"outbox", "after", "key"})
	if !slices.Equal(x.Connections(), y.Connections()) || len(x.Components()) != 4 {
		t.Errorf("%+v\n%+v", x, y)
	}
	if len(d.Components) != 3 || len(d.Connections) != 2 || d.Connections[1].Safe {
		t.Errorf("the design changed: %+v", d)
	}
	if d.Cost([]string{"later", "outbox"}) != 3 {
		t.Error("cost")
	}
}

func TestADesignMustHoldTogether(t *testing.T) {
	for want, change := range map[string]func(*Design){
		"no zone \"z\"":       func(d *Design) { d.Components[0].Copies = []string{"z"} },
		"kind of the model":   func(d *Design) { d.Components[0].Kind = "robot" },
		"names a component":   func(d *Design) { d.Connections[0].To = "nothing" },
		"listed twice":        func(d *Design) { d.Components[1].ID = "web" },
		"is no other change":  func(d *Design) { d.Changes[0].Needs = []string{"later"} },
		"4 to 8 scenarios":    func(d *Design) { d.Scenarios = d.Scenarios[:3] },
		"one thing":           func(d *Design) { d.Scenarios[0].Events = []Event{{Lose: "a", Down: "mail"}} },
		"how slow":            func(d *Design) { d.Scenarios[0].Events = []Event{{Slow: "mail"}} },
		"a load and a budget": func(d *Design) { d.Budget = 0 },
		"needs a name and a":  func(d *Design) { d.Work[0].Name = "" },
	} {
		d := design(t)
		change(d)
		if err := d.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestTheRulesAreAtMostTenEachWithASource(t *testing.T) {
	rules, err := Rules()
	if err != nil || len(rules) == 0 || len(rules) > 10 {
		t.Fatalf("%d %v", len(rules), err)
	}
	for i, r := range rules {
		if r.Number != i+1 || r.Text == "" || len(r.Links) == 0 {
			t.Errorf("%+v", r)
		}
		for _, link := range r.Links {
			if !strings.HasPrefix(link, "https://") {
				t.Errorf("rule %d: %s", r.Number, link)
			}
		}
	}
}
