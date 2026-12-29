// A web app that holds on to HOLD_MB of memory, like one with a large cache.
package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
)

var cache []byte

func main() {
	mb, _ := strconv.Atoi(os.Getenv("HOLD_MB"))
	cache = make([]byte, mb<<20)
	for i := 0; i < len(cache); i += 4096 {
		cache[i] = 1 // Touch every page, so that the memory is really used.
	}
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "open") })
	panic(http.ListenAndServe(":8080", nil))
}
