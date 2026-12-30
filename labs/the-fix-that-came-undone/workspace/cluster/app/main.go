// The Wrenfield Museum ticket shop, the payment provider it charges, and the
// visitors who buy tickets. One program, chosen by its first argument.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	switch command {
	case "provider":
		provider()
	case "visitors":
		visitors()
	default:
		shop()
	}
}

func shop() {
	client := &http.Client{Timeout: 3 * time.Second}
	http.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "Wrenfield Museum: timed tickets.")
	})
	http.HandleFunc("/buy", func(w http.ResponseWriter, _ *http.Request) {
		res, err := client.Post(os.Getenv("PAYMENT_URL"), "text/plain", strings.NewReader("one ticket"))
		if err != nil {
			log.Printf("payment failed: %v", err)
			http.Error(w, "payment failed", http.StatusBadGateway)
			return
		}
		defer res.Body.Close()
		answer, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusOK {
			log.Printf("payment failed: %s: %s", res.Status, strings.TrimSpace(string(answer)))
			http.Error(w, "payment failed", http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, "sold")
	})
	serve()
}

// provider stands for the company that takes the payments.
func provider() {
	http.HandleFunc("/v1/charge", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "This address was retired on Monday. Send charges to /v2/charge.", http.StatusGone)
	})
	http.HandleFunc("/v2/charge", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "charged") })
	serve()
}

// serve listens, and lets a copy that is being removed finish: the cluster goes
// on sending it visitors for a moment after it is told to stop.
func serve() {
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGTERM)
		<-stop
		time.Sleep(4 * time.Second)
		os.Exit(0)
	}()
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func visitors() {
	client := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	for {
		sold, failed := 0, 0
		for range 10 {
			res, err := client.Post("http://cluster:30080/buy", "text/plain", nil)
			if err == nil {
				res.Body.Close()
			}
			if err == nil && res.StatusCode == http.StatusOK {
				sold++
			} else {
				failed++
			}
			time.Sleep(time.Second)
		}
		fmt.Printf("last 10 buyers: %d got a ticket, %d could not pay\n", sold, failed)
	}
}
