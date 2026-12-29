// Tansy Table's app, in one program: the menu and order API, and the worker that
// turns each placed order into a receipt.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	log.SetFlags(log.Ltime)
	receipts, err := openReceipts(os.Getenv("DATA_DIR"))
	if err != nil {
		log.Fatal(err)
	}
	sub := &Subscription{url: os.Getenv("QUEUE_URL"), queue: "orders"}
	go consume(sub, receipts)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("GET /health/messages", func(w http.ResponseWriter, _ *http.Request) {
		count, err := sub.SetAsideCount()
		switch {
		case err != nil:
			reply(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
		case count > 0:
			reply(w, http.StatusServiceUnavailable, map[string]any{"set_aside": count})
		default:
			reply(w, http.StatusOK, map[string]any{"set_aside": 0})
		}
	})
	mux.HandleFunc("GET /menu", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, catalogue)
	})
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		receipt, err := receipts.read(r.PathValue("id"))
		if err != nil {
			reply(w, http.StatusNotFound, map[string]any{"error": "no receipt for this order"})
			return
		}
		reply(w, http.StatusOK, receipt)
	})
	log.Printf("listening on %s", os.Getenv("LISTEN"))
	log.Fatal(http.ListenAndServe(os.Getenv("LISTEN"), mux))
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
