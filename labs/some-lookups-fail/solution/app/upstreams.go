package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Server is one fare server and how quickly it has been answering.
type Server struct {
	Name    string
	URL     string
	Average time.Duration // zero until it has been asked
}

// Pool holds the fare servers. The averages are saved, so that a restarted
// service still knows which servers are quick.
type Pool struct {
	mu      sync.Mutex
	regions map[string][]*Server
	all     []*Server
	file    string
}

// NewPool reads the saved averages, if there are any.
func NewPool(base, stateDir string) *Pool {
	p := &Pool{regions: map[string][]*Server{}, file: filepath.Join(stateDir, "servers.json")}
	saved := map[string]float64{} // server name to average in milliseconds
	if data, err := os.ReadFile(p.file); err == nil {
		_ = json.Unmarshal(data, &saved)
	}
	for _, name := range []string{"north-1", "north-2", "south-1", "south-2"} {
		region, _, _ := strings.Cut(name, "-")
		server := &Server{Name: name, URL: base + "/" + name}
		// A saved average that is not possible is forgotten, and measured again.
		if average := time.Duration(saved[name] * float64(time.Millisecond)); average > 0 {
			server.Average = average
		}
		p.regions[region] = append(p.regions[region], server)
		p.all = append(p.all, server)
	}
	return p
}

// Choose returns the server of a region that is likely to answer first. A little
// chance is added, so that two servers of about the same speed share the work.
func (p *Pool) Choose(region string) *Server {
	p.mu.Lock()
	defer p.mu.Unlock()
	var best *Server
	var bestScore int64
	servers := p.regions[region]
	for _, i := range rand.Perm(len(servers)) {
		// rand.Int63n panics on a number that is not above zero.
		average := max(int64(servers[i].Average), 0)
		score := average + rand.Int63n(average/4+1)
		if best == nil || score < bestScore {
			best, bestScore = servers[i], score
		}
	}
	return best
}

// Record folds one measurement into a server's average.
func (p *Pool) Record(server *Server, took time.Duration) {
	if took <= 0 {
		return // no request takes less than no time
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if server.Average == 0 {
		server.Average = took
	} else {
		server.Average = (3*server.Average + took) / 4
	}
	p.save()
}

// ServerState is what GET /servers shows for one server.
type ServerState struct {
	Name      string  `json:"name"`
	AverageMS float64 `json:"average_ms"`
}

// List returns the servers in a fixed order.
func (p *Pool) List() []ServerState {
	p.mu.Lock()
	defer p.mu.Unlock()
	list := make([]ServerState, len(p.all))
	for i, s := range p.all {
		list[i] = ServerState{s.Name, float64(s.Average) / float64(time.Millisecond)}
	}
	return list
}

// Summary is one line for the log.
func (p *Pool) Summary() string {
	var parts []string
	for _, s := range p.List() {
		parts = append(parts, fmt.Sprintf("%s %.0fms", s.Name, s.AverageMS))
	}
	return strings.Join(parts, ", ")
}

func (p *Pool) save() {
	saved := map[string]float64{}
	for _, s := range p.all {
		saved[s.Name] = float64(s.Average) / float64(time.Millisecond)
	}
	data, err := json.Marshal(saved)
	if err != nil || os.WriteFile(p.file+".new", data, 0o644) != nil {
		return
	}
	_ = os.Rename(p.file+".new", p.file)
}
