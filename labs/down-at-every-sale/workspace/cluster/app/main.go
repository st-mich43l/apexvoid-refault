// The Copperbeech Records shop, the warehouse it asks about stock, and the
// people who visit. One program, chosen by its first argument.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "warehouse":
		warehouse()
	case "visit":
		visit(os.Args[2:])
	case "customers":
		customers()
	default:
		shop()
	}
}

func shop() {
	// A rare bug leaves this lock taken, and every request then waits for it.
	var lock sync.RWMutex
	handle := func(pattern string, answer func(http.ResponseWriter, *http.Request)) {
		http.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			lock.RLock()
			defer lock.RUnlock()
			answer(w, r)
		})
	}
	client := &http.Client{Timeout: 30 * time.Second}
	stock := func(ctx context.Context, record int) (string, error) {
		url := fmt.Sprintf("http://warehouse:8080/stock/%d", record)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return "", err
		}
		res, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		left, err := io.ReadAll(res.Body)
		return string(left), err
	}
	handle("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "Copperbeech Records. This Friday: limited pressings.")
	})
	handle("/records/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.PathValue("n"))
		left, err := stock(r.Context(), n)
		if err != nil {
			http.Error(w, "the warehouse did not answer", http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, "record %d, left: %s", n, left)
	})
	handle("/health", func(w http.ResponseWriter, r *http.Request) {
		if _, err := stock(r.Context(), 0); err != nil {
			http.Error(w, "the warehouse did not answer", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	handle("/ping", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })
	http.HandleFunc("/debug/hang", func(w http.ResponseWriter, _ *http.Request) {
		go lock.Lock()
		fmt.Fprintln(w, "hanging")
	})
	go drain()
	panic(http.ListenAndServe(":8080", nil))
}

// warehouse answers slower the more it is asked at once.
func warehouse() {
	var waiting, fixed atomic.Int64
	http.HandleFunc("/stock/{n}", func(w http.ResponseWriter, r *http.Request) {
		now := waiting.Add(1)
		defer waiting.Add(-1)
		delay := 20*time.Millisecond + time.Duration(max(0, now-20))*25*time.Millisecond
		if ms := fixed.Load(); ms > 0 {
			delay = time.Duration(ms) * time.Millisecond
		}
		select {
		case <-time.After(delay):
			fmt.Fprintln(w, 1+rand.IntN(40))
		case <-r.Context().Done():
		}
	})
	// For rehearsals: a fixed delay for every answer, or 0 to go by the load.
	http.HandleFunc("/rehearse", func(w http.ResponseWriter, r *http.Request) {
		ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
		fixed.Store(int64(ms))
		fmt.Fprintln(w, "ok")
	})
	go drain()
	panic(http.ListenAndServe(":8080", nil))
}

// drain lets a copy that is being removed finish: the cluster goes on sending
// it visitors for a moment after it is told to stop.
func drain() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	<-stop
	time.Sleep(4 * time.Second)
	os.Exit(0)
}

type tally struct{ answered, lost atomic.Int64 }

// browse visits the shop as `people` visitors at once until ctx ends.
func browse(ctx context.Context, base string, people int, patience time.Duration, page func() string, t *tally) {
	client := &http.Client{Timeout: patience, Transport: &http.Transport{DisableKeepAlives: true}}
	var wg sync.WaitGroup
	for range people {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				res, err := client.Get(base + page())
				if err == nil {
					io.Copy(io.Discard, res.Body)
					res.Body.Close()
				}
				if err == nil && res.StatusCode == http.StatusOK {
					t.answered.Add(1)
				} else {
					t.lost.Add(1)
				}
				time.Sleep(200 * time.Millisecond)
			}
		}()
	}
	wg.Wait()
}

func record() string { return "/records/" + strconv.Itoa(1+rand.IntN(500)) }

// visit is for rehearsals and checks. It prints how many visits were lost and
// exits with an error if any was.
func visit(args []string) {
	flags := flag.NewFlagSet("visit", flag.ExitOnError)
	people := flags.Int("people", 6, "visitors at once")
	length := flags.Duration("for", 20*time.Second, "how long")
	patience := flags.Duration("patience", 8*time.Second, "how long a visitor waits")
	pages := flags.String("pages", "records", "front or records")
	flags.Parse(args)
	page := record
	if *pages == "front" {
		page = func() string { return "/" }
	}
	ctx, cancel := context.WithTimeout(context.Background(), *length)
	defer cancel()
	var t tally
	browse(ctx, "http://cluster:30080", *people, *patience, page, &t)
	fmt.Printf("%d visits answered, %d not\n", t.answered.Load(), t.lost.Load())
	if t.lost.Load() > 0 || t.answered.Load() == 0 {
		os.Exit(1)
	}
}

// customers come all day, and in a rush when new records drop.
func customers() {
	page := func() string {
		if rand.IntN(4) == 0 {
			return "/"
		}
		return record()
	}
	for {
		for _, hour := range []struct {
			name   string
			people int
			length time.Duration
		}{{"quiet", 4, 30 * time.Second}, {"record drop", 120, 40 * time.Second}, {"quiet", 4, 50 * time.Second}} {
			for passed := time.Duration(0); passed < hour.length; passed += 10 * time.Second {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				var t tally
				browse(ctx, "http://cluster:30080", hour.people, 8*time.Second, page, &t)
				cancel()
				fmt.Printf("%s: %d visits answered, %d not\n", hour.name, t.answered.Load(), t.lost.Load())
			}
		}
	}
}
