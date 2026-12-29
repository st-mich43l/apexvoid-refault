package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
)

// Memory for the signals is set aside once, so that scoring never allocates.
const maxSignals = 200

type Signal struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
}

type Rules struct {
	Version string
	signals [maxSignals]Signal
	count   int
}

// parse accepts a rules file only if the gateway can run on it. Our own teams
// generate the file, and it is checked like any other input.
func parse(data []byte) (*Rules, error) {
	var file struct {
		Version string
		Signals []Signal
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("the file cannot be read: %w", err)
	}
	if n := len(file.Signals); n == 0 || n > maxSignals {
		return nil, fmt.Errorf("version %s has %d signals, and it must have 1 to %d", file.Version, n, maxSignals)
	}
	seen := map[string]bool{}
	for _, signal := range file.Signals {
		if seen[signal.Name] {
			return nil, fmt.Errorf("version %s lists %q more than once", file.Version, signal.Name)
		}
		seen[signal.Name] = true
	}
	rules := &Rules{Version: file.Version, count: len(file.Signals)}
	copy(rules.signals[:], file.Signals)
	return rules, nil
}

// score adds the weights of the signals that fire for this rider.
func (r *Rules) score(rider string) int {
	total := 0
	for _, signal := range r.signals[:r.count] {
		hash := fnv.New32a()
		hash.Write([]byte(rider + "/" + signal.Name))
		if hash.Sum32()%40 == 0 {
			total += signal.Weight
		}
	}
	return total
}
