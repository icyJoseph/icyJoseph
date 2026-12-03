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

// MaxDuration caps the request in seconds. The animation runs for about 8s.
const MaxDuration = 15

const (
	home       = "\x1b[H\x1b[2J"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	weekDelay  = 70 * time.Millisecond
	charDelay  = 35 * time.Millisecond
)

var shades = []rune(" ░▒▓█")

var card = []string{
	"Joseph Chamochumbi, Señor Developer",
	"Next.js at Vercel",
	"icyjoseph.dev",
}

// Sample values for now. A build step would snapshot real data here.
//
//go:embed contributions.json
var raw []byte

var weeks = func() [][7]int {
	var data struct {
		Weeks [][7]int `json:"weeks"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		panic(err)
	}
	return data.Weeks
}()

func GET(w http.ResponseWriter, r *http.Request) {
	if !isTerminal(r.UserAgent()) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "try: curl -N icyjoseph.dev/live")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unavailable", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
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

	if !frame(hideCursor, 0) {
		return
	}
	defer fmt.Fprint(w, showCursor)

	for n := 1; n <= len(weeks); n++ {
		if !frame(home+heatmap(n), weekDelay) {
			return
		}
	}

	for _, line := range card {
		if !frame("\n  ", 0) {
			return
		}
		for _, c := range line {
			if !frame(string(c), charDelay) {
				return
			}
		}
		if !pause(ctx, 300*time.Millisecond) {
			return
		}
	}
	frame("\n\n", 0)
}

// heatmap renders the first n weeks as 7 rows, one column per week.
func heatmap(n int) string {
	var b strings.Builder
	b.WriteString("\n")
	for day := 0; day < 7; day++ {
		b.WriteString("  ")
		for week := 0; week < len(weeks); week++ {
			level := 0
			if week < n {
				level = min(weeks[week][day], len(shades)-1)
			}
			b.WriteRune(shades[level])
		}
		b.WriteString("\n")
	}
	return b.String()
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

func isTerminal(ua string) bool {
	ua = strings.ToLower(ua)
	for _, s := range []string{"curl", "wget", "httpie"} {
		if strings.Contains(ua, s) {
			return true
		}
	}
	return false
}
