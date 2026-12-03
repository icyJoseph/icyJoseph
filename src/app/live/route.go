package route

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// MaxDuration caps the request in seconds. The animation runs for about 4s.
const MaxDuration = 15

const (
	weekDelay = 35 * time.Millisecond
	charDelay = 14 * time.Millisecond
	lineDelay = 140 * time.Millisecond
	holdDelay = 470 * time.Millisecond
)

var card = []string{
	"Joseph Chamochumbi, Señor Developer",
	"Next.js at Vercel",
	"icyjoseph.dev",
}

// Sample values for now. A build step would snapshot real data here.
//
//go:embed contributions.json
var raw []byte

type snapshot struct {
	Year   int      `json:"year"`
	Sample bool     `json:"sample"`
	Weeks  [][7]int `json:"weeks"`
}

var data = func() snapshot {
	var d snapshot
	if err := json.Unmarshal(raw, &d); err != nil {
		panic(err)
	}
	if d.Year == 0 {
		d.Year = 2026
	}
	return d
}()

// Laid out once per process, one per output format.
var (
	terminal = ansi{buildScreen(" ctrl-c to quit ")}
	browser  = page{buildScreen("")}
)

// painter turns each step of the animation into bytes for one format.
type painter interface {
	contentType() string
	start() string
	week(week, active int) string
	char(line, i int) string
	end() string
}

func GET(w http.ResponseWriter, r *http.Request) {
	p := pick(r)

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unavailable", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", p.contentType())
	w.Header().Set("Vary", "Accept")
	// no-transform stops the Next.js server from gzipping, which buffers the stream.
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	if r.Method == http.MethodHead {
		return
	}

	ctx := r.Context()
	frame := func(s string, d time.Duration) bool {
		if _, err := fmt.Fprint(w, s); err != nil {
			return false
		}
		flusher.Flush()
		return pause(ctx, d)
	}

	if !frame(p.start(), 0) {
		return
	}
	defer fmt.Fprint(w, p.end())

	active := 0
	for week := range data.Weeks {
		for day := 0; day < 7; day++ {
			if level(week, day) > 0 {
				active++
			}
		}
		if !frame(p.week(week, active), weekDelay) {
			return
		}
	}

	for i, line := range card {
		if !pause(ctx, lineDelay) {
			return
		}
		for j := range []rune(line) {
			if !frame(p.char(i, j), charDelay) {
				return
			}
		}
	}
	pause(ctx, holdDelay)
}

// pick chooses the format from the Accept header: browsers ask for HTML,
// curl, Wget and HTTPie send */*. ?format=ansi or ?format=html overrides it.
func pick(r *http.Request) painter {
	switch r.URL.Query().Get("format") {
	case "ansi":
		return terminal
	case "html":
		return browser
	}
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		return browser
	}
	return terminal
}

func pause(ctx context.Context, d time.Duration) bool {
	if d == 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
