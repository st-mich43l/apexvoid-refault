package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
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

// load reads the rules file. The signals team generates it, so it is trusted.
func load(path string) *Rules {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("rules: %v", err))
	}
	var file struct {
		Version string
		Signals []Signal
	}
	if err := json.Unmarshal(data, &file); err != nil {
		panic(fmt.Sprintf("rules: %v", err))
	}
	if len(file.Signals) > maxSignals {
		panic(fmt.Sprintf("rules: version %s has %d signals, and there is room for %d", file.Version, len(file.Signals), maxSignals))
	}
	rules := &Rules{Version: file.Version, count: len(file.Signals)}
	copy(rules.signals[:], file.Signals)
	return rules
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
