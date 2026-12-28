// The gateway every bike unlock goes through. It scores each one with the
// signals in RULES_FILE, which another team republishes all day.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

var (
	current atomic.Pointer[Rules] // The last good rules. Nil until there are any.
	refused atomic.Bool           // Whether the newest file was turned down.
	problem string                // Why, so that each reason is logged once.
)

func main() {
	log.SetFlags(log.Ltime)
	path := os.Getenv("RULES_FILE")
	saved := filepath.Join(os.Getenv("STATE_DIR"), "last-good.json")
	every, err := time.ParseDuration(os.Getenv("RELOAD_INTERVAL"))
	if err != nil {
		log.Fatal("RELOAD_INTERVAL: ", err)
	}

	// Start from the last file that worked, then look at the newest one.
	if data, err := os.ReadFile(saved); err == nil {
		if rules, err := parse(data); err == nil {
			current.Store(rules)
			log.Printf("starting with the saved rules %s: %d signals", rules.Version, rules.count)
		}
	}
	refresh(path, saved)
	go func() {
		for range time.Tick(every) {
			refresh(path, saved)
		}
	}()

	http.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	http.HandleFunc("GET /health/config", configHealth)
	http.HandleFunc("GET /unlock", unlock)
	log.Fatal(http.ListenAndServe(os.Getenv("LISTEN"), nil))
}

// refresh takes the newest file if it is good, and otherwise keeps what is in use.
func refresh(path, saved string) {
	data, err := os.ReadFile(path)
	var next *Rules
	if err == nil {
		next, err = parse(data)
	}
	if err != nil {
		refused.Store(true)
		if err.Error() != problem {
			problem = err.Error()
			log.Printf("refused the newest rules, keeping the last good ones: %v", err)
		}
		return
	}
	refused.Store(false)
	problem = ""
	if now := current.Load(); now != nil && now.Version == next.Version {
		return
	}
	current.Store(next)
	log.Printf("loaded rules %s: %d signals", next.Version, next.count)
	if err := save(saved, data); err != nil {
		log.Printf("could not save a copy of the rules: %v", err)
	}
}

// save replaces the copy in one step, so that a restart never reads half a file.
func save(path string, data []byte) error {
	if err := os.WriteFile(path+".new", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// configHealth is what the on-call alert watches.
func configHealth(w http.ResponseWriter, _ *http.Request) {
	status := http.StatusOK
	if refused.Load() {
		status = http.StatusServiceUnavailable
	}
	reply(w, status, map[string]any{"newest_refused": refused.Load()})
}

func unlock(w http.ResponseWriter, r *http.Request) {
	rules := current.Load()
	if rules == nil {
		reply(w, http.StatusServiceUnavailable, map[string]any{"detail": "no usable rules yet"})
		return
	}
	score := rules.score(r.URL.Query().Get("rider"))
	reply(w, http.StatusOK, map[string]any{
		"allowed": score < 100,
		"score":   score,
		"rules":   rules.Version,
		"signals": rules.count,
	})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
