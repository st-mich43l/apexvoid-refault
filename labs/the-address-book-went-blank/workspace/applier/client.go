package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Store is the client of the record store. See store/store.py for what it offers.
type Store struct {
	url    string
	worker string
	client http.Client
}

// Record is what one name points at. The revision goes up with every write.
type Record struct {
	Plan     int `json:"plan"`
	Revision int `json:"revision"`
}

// Plan lists the addresses every name should have.
type Plan struct {
	Number    int                 `json:"plan"`
	Endpoints map[string][]string `json:"endpoints"`
}

// NewStore returns a client that says which worker it speaks for.
func NewStore(url, worker string) *Store {
	return &Store{url: url, worker: worker, client: http.Client{Timeout: 30 * time.Second}}
}

func (s *Store) call(method, path string, request, reply any) error {
	var body io.Reader
	if request != nil {
		data, err := json.Marshal(request)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	r, err := http.NewRequest(method, s.url+path, body)
	if err != nil {
		return err
	}
	r.Header.Set("X-Worker", s.worker)
	response, err := s.client.Do(r)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s", method, path, response.Status)
	}
	if reply == nil {
		return nil
	}
	return json.NewDecoder(response.Body).Decode(reply)
}

// Plans returns the numbers of the plans that exist.
func (s *Store) Plans() ([]int, error) {
	var plans []int
	return plans, s.call("GET", "/plans", nil, &plans)
}

// Plan reads one plan.
func (s *Store) Plan(number int) (Plan, error) {
	var plan Plan
	return plan, s.call("GET", fmt.Sprintf("/plans/%d", number), nil, &plan)
}

// DeletePlan removes a plan.
func (s *Store) DeletePlan(number int) error {
	return s.call("DELETE", fmt.Sprintf("/plans/%d", number), nil, nil)
}

// Records returns every name and what it points at.
func (s *Store) Records() (map[string]Record, error) {
	var records map[string]Record
	return records, s.call("GET", "/records", nil, &records)
}

// Point writes a record.
func (s *Store) Point(name string, plan int, by string) error {
	return s.call("PUT", "/records/"+name, map[string]any{"plan": plan, "by": by}, nil)
}

// Lock takes a lease on a name. It runs out by itself after ttl.
func (s *Store) Lock(name, by string, ttl time.Duration) error {
	return s.call("POST", "/locks/"+name, map[string]any{"by": by, "ttl_ms": ttl.Milliseconds()}, nil)
}

// Unlock gives the lease back.
func (s *Store) Unlock(name, by string) {
	_ = s.call("DELETE", "/locks/"+name+"?by="+by, nil, nil)
}
