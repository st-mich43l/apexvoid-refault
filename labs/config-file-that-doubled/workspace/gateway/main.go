// The gateway every bike unlock goes through. It scores each one with the
// signals in RULES_FILE, which another team republishes all day.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var current atomic.Pointer[Rules]

func main() {
	log.SetFlags(log.Ltime)
	path := os.Getenv("RULES_FILE")
	every, err := time.ParseDuration(os.Getenv("RELOAD_INTERVAL"))
	if err != nil {
		log.Fatal("RELOAD_INTERVAL: ", err)
	}

	current.Store(load(path))
	log.Printf("loaded rules %s: %d signals", current.Load().Version, current.Load().count)
	go reload(path, every)

	http.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	http.HandleFunc("GET /unlock", unlock)
	log.Fatal(http.ListenAndServe(os.Getenv("LISTEN"), nil))
}

// reload picks up a new version of the rules soon after it is published.
func reload(path string, every time.Duration) {
	for range time.Tick(every) {
		next := load(path)
		if next.Version != current.Load().Version {
			current.Store(next)
			log.Printf("loaded rules %s: %d signals", next.Version, next.count)
		}
	}
}

func unlock(w http.ResponseWriter, r *http.Request) {
	rules := current.Load()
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
