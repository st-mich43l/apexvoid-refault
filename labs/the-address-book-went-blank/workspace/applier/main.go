// Command applier keeps the address book in step with the newest plan. Two of
// them run, so that one can be lost.
package main

import (
	"fmt"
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
	store  *Store
	worker string
}

// apply moves every name to the newest plan, then cleans up.
func (a *applier) apply() error {
	plans, err := a.store.Plans()
	if err != nil || len(plans) == 0 {
		return err
	}
	latest := slices.Max(plans)

	records, err := a.store.Records()
	if err != nil {
		return err
	}
	// Is this plan newer than the one in use?
	if inUse := records["api"].Plan; inUse != 0 {
		current, err := a.store.Plan(inUse)
		if err != nil {
			return fmt.Errorf("cannot read the plan in use, %d: %w", inUse, err)
		}
		if latest <= current.Number {
			return nil
		}
	}

	for _, name := range names {
		if err := a.point(name, latest); err != nil {
			log.Printf("%s: %s not moved to plan %d: %v", a.worker, name, latest, err)
			continue
		}
		log.Printf("%s: %s now follows plan %d", a.worker, name, latest)
	}
	return a.cleanUp(latest)
}

// point writes one record, while holding the lock for its name.
func (a *applier) point(name string, plan int) error {
	for try := 0; ; try++ {
		err := a.store.Lock(name, a.worker, 2*time.Second)
		if err == nil {
			break
		}
		if try == 50 {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	defer a.store.Unlock(name, a.worker)
	return a.store.Point(name, plan, a.worker)
}

func (a *applier) cleanUp(latest int) error {
	plans, err := a.store.Plans()
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if plan < latest-keep {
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
	a := &applier{store: NewStore(os.Getenv("STORE_URL"), os.Getenv("WORKER")), worker: os.Getenv("WORKER")}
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
