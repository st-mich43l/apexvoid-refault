// Command lookup answers "what does this crossing cost?" by asking one of the
// fare servers of the route's region.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// timeOfDay is the date and time of the machine this service runs on.
func timeOfDay() time.Time {
	now := time.Now().Round(0)
	if text, err := os.ReadFile(os.Getenv("CLOCK_FILE")); err == nil {
		if ms, err := strconv.Atoi(strings.TrimSpace(string(text))); err == nil {
			now = now.Add(time.Duration(ms) * time.Millisecond)
		}
	}
	return now
}

func logf(format string, args ...any) {
	log.Print(timeOfDay().Format("15:04:05.000 ") + fmt.Sprintf(format, args...))
}

type api struct {
	pool   *Pool
	client http.Client
}

// ask sends one request to a fare server and records how long it took.
func (a *api) ask(server *Server, route string) (int, error) {
	url := fmt.Sprintf("%s/fare/%s", server.URL, route)
	// time.Now carries a monotonic reading, which time.Since uses. A change to the
	// machine's time does not move it. A timestamp turned into a number loses it.
	started := time.Now()
	response, err := a.client.Get(url)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	var reply struct{ Pence int }
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
		return 0, err
	}
	a.pool.Record(server, time.Since(started))
	return reply.Pence, nil
}

func (a *api) fare(w http.ResponseWriter, r *http.Request) {
	route := r.PathValue("route")
	region, _, _ := strings.Cut(route, "-")
	server := a.pool.Choose(region)
	if server == nil {
		reply(w, http.StatusNotFound, map[string]string{"error": "no such route"})
		return
	}
	pence, err := a.ask(server, route)
	if err != nil {
		logf("fare %s from %s: %v", route, server.Name, err)
		reply(w, http.StatusBadGateway, map[string]string{"error": "no fare just now"})
		return
	}
	reply(w, http.StatusOK, map[string]any{
		"route": route, "pence": pence, "server": server.Name,
		"quoted_at": timeOfDay().Format(time.RFC3339Nano),
	})
}

// recovered keeps one failed request from taking the service down.
func recovered(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if problem := recover(); problem != nil {
				logf("%s: panic: %v", r.URL.Path, problem)
				reply(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func main() {
	log.SetFlags(0)
	pool := NewPool(os.Getenv("FARES_URL"), os.Getenv("STATE_DIR"))
	a := &api{pool: pool, client: http.Client{Timeout: 2 * time.Second}}
	go func() {
		for range time.Tick(5 * time.Second) {
			logf("average response: %s", pool.Summary())
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /fare/{route}", a.fare)
	mux.HandleFunc("GET /servers", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, pool.List())
	})
	logf("listening on %s", os.Getenv("LISTEN"))
	log.Fatal(http.ListenAndServe(os.Getenv("LISTEN"), recovered(mux)))
}
