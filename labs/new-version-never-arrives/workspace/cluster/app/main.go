// The Bramblecote Seeds shop. Version 2 adds a planting calendar: what to sow
// where, week by week.
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// version is set when the image is built.
var version = "1"

const (
	varieties = 1000
	areas     = 125
	weeks     = 52
)

type sowing struct{ variety, area, week, days int32 }

var calendar []sowing

func buildCalendar() {
	calendar = make([]sowing, 0, varieties*areas*weeks)
	for v := range varieties {
		for a := range areas {
			for w := range weeks {
				calendar = append(calendar, sowing{int32(v), int32(a), int32(w + 1), int32(7 + (v+a+w)%21)})
			}
		}
	}
}

// export answers with the first lines of the calendar as CSV.
func export(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 1000 {
		limit = 100
	}
	var out bytes.Buffer
	out.Grow(len(calendar) * 45)
	var line []byte
	for _, s := range calendar {
		line = append(line[:0], "variety-"...)
		line = strconv.AppendInt(line, int64(s.variety), 10)
		line = append(line, ",area-"...)
		line = strconv.AppendInt(line, int64(s.area), 10)
		line = append(line, ",week-"...)
		line = strconv.AppendInt(line, int64(s.week), 10)
		line = append(line, ",sow-within-days,"...)
		line = strconv.AppendInt(line, int64(s.days), 10)
		out.Write(append(line, '\n'))
	}
	for range limit {
		next, err := out.ReadBytes('\n')
		if err != nil {
			return
		}
		w.Write(next)
	}
}

func main() {
	if version != "1" {
		buildCalendar()
		http.HandleFunc("/calendar.csv", export)
	}
	http.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "Bramblecote Seeds, version %s\n", version)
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
