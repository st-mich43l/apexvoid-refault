// Command applier keeps the address book in step with the newest plan. Two of
// them run, so that one can be lost.
package main

import (
	"errors"
	"log"
	"os"
	"slices"
	"strconv"
	"time"
)

var names = []string{"api", "api-v6", "uploads"}

// Plans older than the newest few are cleaned away.
const keep = 2

type applier struct {
	store   *Store
	worker  string
	refused map[string]int // the plan last refused for a name, to log it once
}

// apply moves every name to the newest plan, then cleans up.
//
// It never reads the plan in use. If that plan is gone, the number in the record
// still says how old the record is, and writing a newer plan repairs it.
func (a *applier) apply() error {
	plans, err := a.store.Plans()
	if err != nil || len(plans) == 0 {
		return err
	}
	latest, err := a.store.Plan(slices.Max(plans))
	if err != nil {
		return err
	}
	var failed error
	for _, name := range names {
		if err := a.move(name, latest); err != nil {
			failed = err
		}
	}
	return errors.Join(failed, a.cleanUp(latest.Number))
}

// move points one name at a plan, unless that would take it back or empty it.
func (a *applier) move(name string, plan Plan) error {
	for {
		records, err := a.store.Records()
		if err != nil {
			return err
		}
		record := records[name]
		if record.Plan >= plan.Number {
			return nil
		}
		// An old answer is better than none: keep what the name has.
		if len(plan.Endpoints[name]) == 0 {
			if a.refused[name] != plan.Number {
				a.refused[name] = plan.Number
				log.Printf("%s: refused plan %d for %s: it has no address", a.worker, plan.Number, name)
			}
			return nil
		}
		err = a.store.Point(name, plan.Number, record.Revision, a.worker)
		if errors.Is(err, ErrChanged) {
			continue // somebody else wrote it: look again
		}
		if err == nil {
			log.Printf("%s: %s now follows plan %d", a.worker, name, plan.Number)
		}
		return err
	}
}

// cleanUp removes only plans older than every plan in use. A record only ever
// moves to a newer plan, so such a plan cannot come into use again.
func (a *applier) cleanUp(latest int) error {
	records, err := a.store.Records()
	if err != nil {
		return err
	}
	oldest := latest - keep
	for _, record := range records {
		oldest = min(oldest, record.Plan)
	}
	plans, err := a.store.Plans()
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if plan < oldest {
			if err := a.store.DeletePlan(plan); err != nil {
				return err
			}
			log.Printf("%s: removed old plan %d", a.worker, plan)
		}
	}
	return nil
}

func main() {
	poll, err := strconv.Atoi(os.Getenv("POLL_MS"))
	if err != nil || poll <= 0 {
		poll = 1000
	}
	a := &applier{store: NewStore(os.Getenv("STORE_URL"), os.Getenv("WORKER")), worker: os.Getenv("WORKER"), refused: map[string]int{}}
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	last := ""
	for {
		err := a.apply()
		if err != nil && err.Error() != last {
			log.Printf("%s: %v", a.worker, err)
		}
		if last = ""; err != nil {
			last = err.Error()
		}
		time.Sleep(time.Duration(poll) * time.Millisecond)
	}
}
