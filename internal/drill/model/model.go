// Package model is the simplified model of a system that architecture drills are
// marked on: a design as data, changes to it, and what becomes of one request in
// a scenario. It applies the general rules of rules.json and knows nothing of
// any one drill.
package model

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

//go:embed rules.json
var rulesJSON []byte

// Rule is one of the model's rules, in plain English, with the documentation
// that supports it.
type Rule struct {
	Number int      `json:"rule"`
	Text   string   `json:"text"`
	Links  []string `json:"links"`
}

// Rules returns the rules of the model.
func Rules() ([]Rule, error) {
	var rules []Rule
	err := json.Unmarshal(rulesJSON, &rules)
	return rules, err
}

const (
	Service  = "service"
	Database = "database"
	Queue    = "queue"
	Cache    = "cache"
	Balancer = "balancer"
	External = "external"

	Automatic = "automatic"
	Sync      = "sync"
	AckAfter  = "after"
)

var kinds = []string{Service, Database, Queue, Cache, Balancer, External}

// Kind names a kind as it is written.
var Kind = map[string]string{
	Service: "service", Database: "database", Queue: "queue", Cache: "cache",
	Balancer: "load balancer", External: "external service",
}

type Zone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Component struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Copies names the zone of each copy. The first is the one in charge.
	// An external service has none.
	Copies []string `json:"copies,omitempty"`
	// Capacity is the requests a second one copy takes. Zero is no limit.
	Capacity    int    `json:"capacity,omitempty"`
	Autoscale   bool   `json:"autoscale,omitempty"`
	Failover    string `json:"failover,omitempty"`    // "automatic" or "manual".
	Replication string `json:"replication,omitempty"` // "sync" or "async".
}

// Connection is a call, or, from a queue or a database, a delivery of work.
type Connection struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Waits says that the caller answers its own caller only after this one
	// has answered.
	Waits   bool    `json:"waits,omitempty"`
	Timeout float64 `json:"timeout,omitempty"` // Seconds. Zero is no time limit.
	Retries int     `json:"retries,omitempty"`
	Safe    bool    `json:"safe,omitempty"` // Doing it again is safe.
	Ack     string  `json:"ack,omitempty"`  // A delivery: "before" or "after" the work.
}

// Work is something that must happen for every request that is accepted.
type Work struct {
	Target string `json:"target"`
	Name   string `json:"name"` // "saving the order".
}

// Patch changes a component.
type Patch struct {
	ID          string   `json:"id"`
	Copies      []string `json:"copies,omitempty"` // Replaces them.
	AddCopies   []string `json:"addCopies,omitempty"`
	Autoscale   bool     `json:"autoscale,omitempty"`
	Failover    string   `json:"failover,omitempty"`
	Replication string   `json:"replication,omitempty"`
}

// LinkPatch changes the connections into a component, from one caller or all.
type LinkPatch struct {
	From    string   `json:"from,omitempty"`
	To      string   `json:"to"`
	Waits   *bool    `json:"waits,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
	Retries *int     `json:"retries,omitempty"`
	Safe    *bool    `json:"safe,omitempty"`
	Ack     string   `json:"ack,omitempty"`
}

type Link struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Change is one change a learner may make.
type Change struct {
	ID    string   `json:"id"`
	Text  string   `json:"text"`
	Cost  int      `json:"cost"`
	Needs []string `json:"needs,omitempty"`

	Add        []Component  `json:"add,omitempty"`
	Set        []Patch      `json:"set,omitempty"`
	Connect    []Connection `json:"connect,omitempty"`
	Disconnect []Link       `json:"disconnect,omitempty"`
	Update     []LinkPatch  `json:"update,omitempty"`
}

// Event is one thing that happens in a scenario. Exactly one field is set,
// with Seconds beside Slow.
type Event struct {
	Lose    string  `json:"lose,omitempty"` // A zone.
	Slow    string  `json:"slow,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
	Down    string  `json:"down,omitempty"`
	Dies    string  `json:"dies,omitempty"`  // Restarted half way through its work.
	Twice   string  `json:"twice,omitempty"` // Deliveries to it arrive twice.
	Traffic float64 `json:"traffic,omitempty"`
}

type Scenario struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Events []Event `json:"events"`
}

// Design is a system, what is asked of it and what may be changed.
type Design struct {
	Zones        []Zone       `json:"zones"`
	Entry        string       `json:"entry"`    // Where a request arrives.
	Request      string       `json:"request"`  // "Placing an order".
	Patience     float64      `json:"patience"` // Seconds a customer waits.
	Load         float64      `json:"load"`     // Requests a second, normally.
	Components   []Component  `json:"components"`
	Connections  []Connection `json:"connections"`
	Work         []Work       `json:"work"`
	Requirements []string     `json:"requirements"`
	Budget       int          `json:"budget"`
	Changes      []Change     `json:"changes"`
	Scenarios    []Scenario   `json:"scenarios"`
}

// Find returns the change with that id.
func (d *Design) Find(id string) (Change, bool) {
	i := slices.IndexFunc(d.Changes, func(c Change) bool { return c.ID == id })
	if i < 0 {
		return Change{}, false
	}
	return d.Changes[i], true
}

// Cost is what the chosen changes cost together.
func (d *Design) Cost(chosen []string) int {
	total := 0
	for _, c := range d.Changes {
		if slices.Contains(chosen, c.ID) {
			total += c.Cost
		}
	}
	return total
}

// Without returns the chosen changes but one, and but those that need it.
func (d *Design) Without(chosen []string, id string) []string {
	gone := map[string]bool{id: true}
	for range d.Changes { // Long enough for any chain of needs.
		for _, c := range d.Changes {
			if slices.ContainsFunc(c.Needs, func(n string) bool { return gone[n] }) {
				gone[c.ID] = true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(chosen), func(c string) bool { return gone[c] })
}

// System is a design with some changes made.
type System struct {
	components  []Component
	connections []Connection
}

func (s System) Components() []Component   { return s.components }
func (s System) Connections() []Connection { return s.connections }

func (s System) component(id string) (Component, bool) {
	i := slices.IndexFunc(s.components, func(c Component) bool { return c.ID == id })
	if i < 0 {
		return Component{}, false
	}
	return s.components[i], true
}

// Apply makes the chosen changes, in the order the design lists them, so that
// the order a learner made them in changes nothing.
func (d *Design) Apply(chosen []string) System {
	var s System
	for _, c := range d.Components {
		c.Copies = slices.Clone(c.Copies)
		s.components = append(s.components, c)
	}
	s.connections = slices.Clone(d.Connections)
	var changes []Change
	for _, c := range d.Changes {
		if slices.Contains(chosen, c.ID) {
			changes = append(changes, c)
		}
	}
	// What is added first, then what is changed: a change may name either.
	for _, change := range changes {
		for _, added := range change.Add {
			if _, ok := s.component(added.ID); !ok {
				added.Copies = slices.Clone(added.Copies)
				s.components = append(s.components, added)
			}
		}
		for _, link := range change.Connect {
			if !slices.ContainsFunc(s.connections, func(c Connection) bool { return c.From == link.From && c.To == link.To }) {
				s.connections = append(s.connections, link)
			}
		}
	}
	patch := func(apply func(p Patch, c *Component)) {
		for _, change := range changes {
			for _, p := range change.Set {
				for i := range s.components {
					if s.components[i].ID == p.ID {
						apply(p, &s.components[i])
					}
				}
			}
		}
	}
	patch(func(p Patch, c *Component) {
		if p.Copies != nil {
			c.Copies = slices.Clone(p.Copies)
		}
	})
	patch(func(p Patch, c *Component) {
		c.Copies = append(c.Copies, p.AddCopies...)
		c.Autoscale = c.Autoscale || p.Autoscale
		if p.Failover != "" {
			c.Failover = p.Failover
		}
		if p.Replication != "" {
			c.Replication = p.Replication
		}
	})
	for _, change := range changes {
		for _, gone := range change.Disconnect {
			s.connections = slices.DeleteFunc(s.connections, func(c Connection) bool { return c.From == gone.From && c.To == gone.To })
		}
		for _, p := range change.Update {
			for i := range s.connections {
				c := &s.connections[i]
				if c.To != p.To || p.From != "" && c.From != p.From {
					continue
				}
				if p.Waits != nil {
					c.Waits = *p.Waits
				}
				if p.Timeout != nil {
					c.Timeout = *p.Timeout
				}
				if p.Retries != nil {
					c.Retries = *p.Retries
				}
				if p.Safe != nil {
					c.Safe = *p.Safe
				}
				if p.Ack != "" {
					c.Ack = p.Ack
				}
			}
		}
	}
	return s
}

// Step is one line of what happened, and the rule that says so. Rule 0 is what
// the scenario or the design says, and needs no rule.
type Step struct {
	Rule int    `json:"rule"`
	Text string `json:"text"`
}

// Outcome is what became of one scenario.
type Outcome struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// The three things every scenario asks: does the request work, is work that
	// was accepted lost, and is any done twice.
	Works bool   `json:"works"`
	Lost  bool   `json:"lost"`
	Twice bool   `json:"twice"`
	Steps []Step `json:"steps"`
}

func (o Outcome) Passed() bool { return o.Works && !o.Lost && !o.Twice }

// run is one scenario being worked out.
type run struct {
	design *Design
	system System
	Outcome

	lost    map[string]bool // Zones.
	slow    map[string]float64
	down    map[string]bool
	dies    map[string]bool
	twice   map[string]bool
	traffic float64

	stopped map[string]bool // Components that do not work.
	stale   map[string]bool // Stores missing their newest writes.
}

func (r *run) say(rule int, format string, args ...any) {
	step := Step{rule, fmt.Sprintf(format, args...)}
	if !slices.Contains(r.Steps, step) {
		r.Steps = append(r.Steps, step)
	}
}

// Evaluate works out one scenario on the design with the chosen changes.
func (d *Design) Evaluate(chosen []string, scenario Scenario) Outcome {
	r := &run{
		design: d, system: d.Apply(chosen), Outcome: Outcome{ID: scenario.ID, Title: scenario.Title, Works: true},
		lost: map[string]bool{}, slow: map[string]float64{}, down: map[string]bool{}, dies: map[string]bool{},
		twice: map[string]bool{}, traffic: 1, stopped: map[string]bool{}, stale: map[string]bool{},
	}
	r.events(scenario.Events)
	r.components()
	r.request()
	for _, work := range d.Work {
		r.work(work)
	}
	r.conclude()
	return r.Outcome
}

func (r *run) name(id string) string {
	if c, ok := r.system.component(id); ok {
		return c.Name
	}
	return id
}

func (r *run) zone(id string) string {
	for _, z := range r.design.Zones {
		if z.ID == id {
			return z.Name
		}
	}
	return id
}

// added is the name of a component that only a change would add.
func (r *run) added(id string) string {
	for _, change := range r.design.Changes {
		for _, c := range change.Add {
			if c.ID == id {
				return c.Name
			}
		}
	}
	return id
}

func (r *run) events(events []Event) {
	// there is false for something the design does not have yet.
	there := func(id string) bool { _, ok := r.system.component(id); return ok }
	for _, e := range events {
		if id := e.Slow + e.Down + e.Dies + e.Twice; id != "" && !there(id) {
			r.say(0, "There is no %s in this design, so this changes nothing.", strings.ToLower(r.added(id)))
		}
		switch {
		case e.Lose != "":
			r.lost[e.Lose] = true
			r.say(0, "%s is lost.", r.zone(e.Lose))
		case e.Slow != "" && there(e.Slow):
			r.slow[e.Slow] = e.Seconds
			r.say(0, "%s takes %g seconds to answer.", r.name(e.Slow), e.Seconds)
		case e.Down != "" && there(e.Down):
			r.down[e.Down] = true
			r.say(0, "%s is down.", r.name(e.Down))
		case e.Dies != "" && there(e.Dies):
			r.dies[e.Dies] = true
			r.say(0, "%s is restarted half way through its work.", r.name(e.Dies))
		case e.Twice != "" && there(e.Twice):
			r.twice[e.Twice] = true
			r.say(0, "The same message reaches %s twice.", r.name(e.Twice))
		case e.Traffic > 0:
			r.traffic = e.Traffic
			r.say(0, "Traffic is %g times normal: %g requests a second.", e.Traffic, e.Traffic*r.design.Load)
		}
	}
}

// left are the zones of a component's copies that are not lost.
func (r *run) left(c Component) []string {
	return slices.DeleteFunc(slices.Clone(c.Copies), func(zone string) bool { return r.lost[zone] })
}

// components finds what still works.
func (r *run) components() {
	for _, c := range r.system.components {
		if c.Kind == External {
			r.stopped[c.ID] = r.down[c.ID]
			continue
		}
		left := r.left(c)
		if len(left) == len(c.Copies) {
			continue
		}
		if len(left) == 0 {
			r.stopped[c.ID] = true
			r.say(1, "Every copy of %s was there. It stops.", c.Name)
			continue
		}
		if c.Kind != Database && c.Kind != Queue && c.Kind != Balancer {
			continue
		}
		moved := r.lost[c.Copies[0]]
		store := c.Kind != Balancer
		switch {
		case moved && c.Failover != Automatic:
			r.stopped[c.ID] = true
			r.say(2, "%s loses the copy in charge. No other takes over by itself, so it is down until somebody acts.", c.Name)
		case store && c.Replication == Sync && len(left) < 2:
			r.stopped[c.ID] = true
			r.say(3, "%s confirms a write only when a second copy has it, and no second copy is left. Writes wait.", c.Name)
		case moved:
			r.say(2, "%s moves to its copy in %s.", c.Name, r.zone(left[0]))
			r.stale[c.ID] = store && c.Replication != Sync
		}
	}
}

// over says that a component gets more requests than its copies take, and by
// how much.
func (r *run) over(c Component) (takes, gets float64, over bool) {
	left := r.left(c)
	if c.Capacity == 0 || c.Autoscale && len(left) > 0 {
		return 0, 0, false
	}
	takes, gets = float64(len(left)*c.Capacity), r.design.Load*r.traffic
	return takes, gets, takes < gets
}

// request follows every call the customer waits for.
func (r *run) request() {
	fail := func(rule int, format string, args ...any) {
		r.Works = false
		r.say(rule, format, args...)
	}
	check := func(c Component) {
		if takes, gets, over := r.over(c); over {
			fail(8, "%s takes %g requests a second with the copies it has, and gets %g. Requests are refused.", c.Name, takes, gets)
		}
	}
	entry, ok := r.system.component(r.design.Entry)
	if !ok || r.stopped[entry.ID] {
		fail(4, "Customers cannot reach %s.", r.name(r.design.Entry))
		return
	}
	check(entry)
	held := 0.0
	seen := map[string]bool{entry.ID: true}
	var follow func(from Component)
	follow = func(from Component) {
		for _, call := range r.system.connections {
			to, ok := r.system.component(call.To)
			if !ok || call.From != from.ID || !call.Waits || seen[to.ID] || !r.Works {
				continue
			}
			seen[to.ID] = true
			if r.stopped[to.ID] {
				fail(4, "%s waits for %s, which is down.", from.Name, to.Name)
				return
			}
			if seconds := r.slow[to.ID]; seconds > 0 {
				if call.Timeout > 0 && seconds > call.Timeout {
					fail(4, "%s gives up on %s after %g seconds, %s. No answer came.", from.Name, to.Name, call.Timeout, times(1+call.Retries))
					return
				}
				held += seconds
				if held > r.design.Patience {
					fail(4, "%s is held for %g seconds waiting for %s. A customer waits %g.", from.Name, seconds, to.Name, r.design.Patience)
					return
				}
			}
			check(to)
			follow(to)
		}
	}
	follow(entry)
}

func times(n int) string {
	if n == 1 {
		return "once"
	}
	return fmt.Sprintf("%d times over", n)
}

// routes are the ways a request's work reaches a component.
func (r *run) routes(target string) [][]Connection {
	var found [][]Connection
	var walk func(at string, path []Connection, seen map[string]bool)
	walk = func(at string, path []Connection, seen map[string]bool) {
		if at == target {
			found = append(found, slices.Clone(path))
			return
		}
		for _, c := range r.system.connections {
			if _, ok := r.system.component(c.To); ok && c.From == at && !seen[c.To] {
				next := maps.Clone(seen)
				next[c.To] = true
				walk(c.To, append(path, c), next)
			}
		}
	}
	walk(r.design.Entry, nil, map[string]bool{r.design.Entry: true})
	return found
}

// work follows one piece of work to where it must get to.
func (r *run) work(work Work) {
	routes := r.routes(work.Target)
	if len(routes) == 0 {
		r.Lost = true
		r.say(0, "No connection leads to %s, so %s never happens.", r.name(work.Target), work.Name)
		return
	}
	for _, route := range routes {
		r.route(work, route)
	}
	// Two routes that both do the work do it twice.
	if len(routes) > 1 && slices.ContainsFunc(routes, func(route []Connection) bool { return !route[len(route)-1].Safe }) {
		r.Twice = true
		r.say(7, "Two routes lead to %s, so %s happens twice.", r.name(work.Target), work.Name)
	}
}

// route follows the work along one route. Until a call that is not waited for,
// or a delivery, the customer is still waiting and holds the work.
func (r *run) route(work Work, route []Connection) {
	const (
		asked    = iota // The customer waits: a failure is theirs to see.
		inMemory        // Answered, and only a process has the work.
		queued          // A store holds the work and delivers it.
	)
	mode, holder, delivery := asked, Component{}, Connection{}
	lose := func(rule int, format string, args ...any) {
		r.Lost = true
		r.say(rule, format, args...)
	}
	repeated := false
	for _, call := range route {
		from, _ := r.system.component(call.From)
		to, _ := r.system.component(call.To)
		if r.stale[to.ID] {
			lose(3, "The newest writes had not reached the other copy of %s. Accepted orders are missing.", to.Name)
		}
		if from.Kind == Queue || from.Kind == Database {
			mode, holder, delivery = queued, to, call
			if r.stopped[to.ID] {
				r.say(6, "%s is down. The work waits in %s.", to.Name, from.Name)
				return
			}
			if r.twice[to.ID] {
				repeated = true
			}
			if r.dies[to.ID] {
				if call.Ack != AckAfter {
					lose(6, "%s had acknowledged the message before doing the work, so nobody has it after the restart.", to.Name)
					return
				}
				repeated = true
				r.say(6, "%s had not acknowledged the message, so it is delivered again.", to.Name)
			}
			continue
		}
		slow := r.slow[to.ID]
		late := slow > 0 && call.Timeout > 0 && slow > call.Timeout
		if mode == asked && call.Waits {
			if late && call.Retries > 0 {
				repeated = true // Each attempt may have done its work.
			}
			continue
		}
		if !call.Waits && mode != inMemory {
			mode, holder = inMemory, from
		}
		_, _, over := r.over(to)
		failed := r.stopped[to.ID] || late || over && mode == inMemory
		switch {
		case mode == inMemory && (r.dies[holder.ID] || len(r.left(holder)) < len(holder.Copies)):
			lose(5, "%s had answered the customer and held %s only in memory. It is gone.", holder.Name, work.Name)
			return
		case failed && mode == queued && delivery.Ack == AckAfter:
			r.say(6, "The call to %s fails. The message is not acknowledged, so it is tried again later.", to.Name)
			repeated = repeated || late // It may have done its work all the same.
		case failed && mode == queued:
			lose(6, "The call to %s fails, and %s had already acknowledged the message. Nothing tries again.", to.Name, holder.Name)
			return
		case failed:
			lose(5, "The call to %s fails, and nothing keeps %s to try again.", to.Name, work.Name)
			return
		}
	}
	if !repeated {
		return
	}
	last := route[len(route)-1]
	if last.Safe {
		r.say(7, "%s can be asked again: it sees that the work is done and does nothing more.", r.name(last.To))
		return
	}
	r.Twice = true
	r.say(7, "%s is asked again and cannot tell, so %s happens twice.", r.name(last.To), work.Name)
}

func (r *run) conclude() {
	if r.Passed() {
		r.say(0, "%s works. Nothing is lost or done twice.", r.design.Request)
		return
	}
	var wrong []string
	if !r.Works {
		wrong = append(wrong, r.design.Request+" fails")
	}
	if r.Lost {
		wrong = append(wrong, "accepted work is lost")
	}
	if r.Twice {
		wrong = append(wrong, "work is done twice")
	}
	text := strings.Join(wrong, ", and ")
	r.say(0, "%s.", strings.ToUpper(text[:1])+text[1:])
}

// Validate checks that a design holds together: every name it uses exists.
func (d *Design) Validate() error {
	zones, ids := map[string]bool{}, map[string]bool{}
	for _, z := range d.Zones {
		if z.ID == "" || z.Name == "" || zones[z.ID] {
			return fmt.Errorf("zone %q needs a name and an id of its own", z.ID)
		}
		zones[z.ID] = true
	}
	known := map[string]bool{} // Every component, also those a change adds.
	component := func(c Component) error {
		switch {
		case c.ID == "" || c.Name == "" || !slices.Contains(kinds, c.Kind):
			return fmt.Errorf("component %q needs a name and a kind of the model", c.ID)
		case c.Kind == External && len(c.Copies) > 0, c.Kind != External && len(c.Copies) == 0:
			return fmt.Errorf("component %s: an external service has no copies, and anything else has some", c.ID)
		}
		for _, z := range c.Copies {
			if !zones[z] {
				return fmt.Errorf("component %s: there is no zone %q", c.ID, z)
			}
		}
		known[c.ID] = true
		return nil
	}
	for _, c := range d.Components {
		if known[c.ID] {
			return fmt.Errorf("component %s is listed twice", c.ID)
		}
		if err := component(c); err != nil {
			return err
		}
	}
	for _, change := range d.Changes {
		if change.ID == "" || change.Text == "" || change.Cost < 0 || ids[change.ID] {
			return fmt.Errorf("change %q needs a text, a cost and an id of its own", change.ID)
		}
		ids[change.ID] = true
		for _, c := range change.Add {
			if err := component(c); err != nil {
				return err
			}
		}
	}
	link := func(from, to string) error {
		if from != "" && !known[from] || !known[to] {
			return fmt.Errorf("the connection from %q to %q names a component there is not", from, to)
		}
		return nil
	}
	links := slices.Clone(d.Connections)
	for _, change := range d.Changes {
		links = append(links, change.Connect...)
		for _, l := range change.Disconnect {
			links = append(links, Connection{From: l.From, To: l.To})
		}
		for _, p := range change.Update {
			if err := link(p.From, p.To); err != nil {
				return err
			}
		}
		for _, p := range change.Set {
			if !known[p.ID] {
				return fmt.Errorf("change %s: there is no component %q", change.ID, p.ID)
			}
			for _, z := range append(slices.Clone(p.Copies), p.AddCopies...) {
				if !zones[z] {
					return fmt.Errorf("change %s: there is no zone %q", change.ID, z)
				}
			}
		}
		for _, need := range change.Needs {
			if _, ok := d.Find(need); !ok || need == change.ID {
				return fmt.Errorf("change %s needs %q, which is no other change", change.ID, need)
			}
		}
	}
	for _, c := range links {
		if err := link(c.From, c.To); err != nil {
			return err
		}
	}
	switch {
	case d.Request == "" || d.Patience <= 0 || d.Load <= 0 || d.Budget <= 0:
		return fmt.Errorf("a design needs a request, a patience, a load and a budget")
	case !known[d.Entry]:
		return fmt.Errorf("there is no component %q for requests to arrive at", d.Entry)
	case len(d.Requirements) == 0 || len(d.Work) == 0 || len(d.Changes) == 0:
		return fmt.Errorf("a design needs requirements, work and allowed changes")
	case len(d.Scenarios) < 4 || len(d.Scenarios) > 8:
		return fmt.Errorf("a drill has 4 to 8 scenarios, not %d", len(d.Scenarios))
	}
	for _, w := range d.Work {
		if !known[w.Target] || w.Name == "" {
			return fmt.Errorf("work %q needs a name and a component", w.Target)
		}
	}
	scenarios := map[string]bool{}
	for _, s := range d.Scenarios {
		if s.ID == "" || s.Title == "" || scenarios[s.ID] || len(s.Events) == 0 {
			return fmt.Errorf("scenario %q needs a title, events and an id of its own", s.ID)
		}
		scenarios[s.ID] = true
		for _, e := range s.Events {
			named := 0
			for _, id := range []string{e.Slow, e.Down, e.Dies, e.Twice} {
				if id != "" {
					named++
					if !known[id] {
						return fmt.Errorf("scenario %s: there is no component %q", s.ID, id)
					}
				}
			}
			if e.Lose != "" {
				named++
				if !zones[e.Lose] {
					return fmt.Errorf("scenario %s: there is no zone %q", s.ID, e.Lose)
				}
			}
			if e.Traffic > 0 {
				named++
			}
			if named != 1 || (e.Slow != "") != (e.Seconds > 0) {
				return fmt.Errorf("scenario %s: each event says one thing, and a slow one says how slow", s.ID)
			}
		}
	}
	return nil
}
