package route

import (
	"context"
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

// painter turns each step of the animation into bytes for one format.
type painter interface {
	contentType() string
	start() string
	week(week, active int) string
	char(line, i int) string
	end() string
}

func GET(w http.ResponseWriter, r *http.Request) {
	html := wantsHTML(r)

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unavailable", http.StatusInternalServerError)
		return
	}

	contentType := ansi{}.contentType()
	if html {
		contentType = page{}.contentType()
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Vary", "Accept")
	// no-transform stops the Next.js server from gzipping, which buffers the stream.
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	if r.Method == http.MethodHead {
		return
	}

	// Load data only for requests that play, so HEAD never waits on a fetch.
	d := calendar(r)
	var p painter = ansi{buildScreen(d, " ctrl-c to quit ")}
	if html {
		p = page{buildScreen(d, "")}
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
	for week := range d.Weeks {
		for day := 0; day < 7; day++ {
			if d.level(week, day) > 0 {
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

// wantsHTML chooses the format from the Accept header: browsers ask for HTML,
// curl, Wget and HTTPie send */*. ?format=ansi or ?format=html overrides it.
func wantsHTML(r *http.Request) bool {
	switch r.URL.Query().Get("format") {
	case "ansi":
		return false
	case "html":
		return true
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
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
