package route

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// snapshot is the rolling 12-month calendar served by /live/data.
type snapshot struct {
	Start string   `json:"start"`
	AsOf  string   `json:"asOf"`
	Total int      `json:"total"`
	Weeks [][7]int `json:"weeks"`

	start, asOf time.Time
}

func parseSnapshot(b []byte) (snapshot, error) {
	var d snapshot
	if err := json.Unmarshal(b, &d); err != nil {
		return d, err
	}
	var err error
	if d.start, err = time.Parse(time.DateOnly, d.Start); err != nil {
		return d, err
	}
	if d.asOf, err = time.Parse(time.DateOnly, d.AsOf); err != nil {
		return d, err
	}
	if len(d.Weeks) == 0 || len(d.Weeks) > 54 {
		return d, errors.New("unexpected number of weeks")
	}
	return d, nil
}

// Last known calendar, dumped from /live/data. Used until a fetch succeeds.
//
//go:embed contributions.json
var raw []byte

var embedded = func() snapshot {
	d, err := parseSnapshot(raw)
	if err != nil {
		panic(err)
	}
	return d
}()

const (
	// How long a fetched calendar is reused before fetching again.
	freshFor = 10 * time.Minute
	// How long a play waits for /live/data before using the last copy.
	fetchTimeout = 800 * time.Millisecond
	// How long to wait before fetching again after a failed fetch.
	retryAfter = time.Minute
)

type cached struct {
	d  snapshot
	at time.Time
}

var last atomic.Pointer[cached]

// calendar returns the newest calendar it can get without holding up the
// play for long. Go routes can't use the Next.js cache, so this fetches
// /live/data, a cached route.ts, and keeps the result in memory. Any
// failure falls back to the last good copy, then the embedded one.
func calendar(r *http.Request) snapshot {
	c := last.Load()
	if c != nil && time.Since(c.at) < freshFor {
		return c.d
	}
	if d, err := fetchCalendar(r); err == nil {
		last.Store(&cached{d, time.Now()})
		return d
	}
	fallback := embedded
	if c != nil {
		fallback = c.d
	}
	// Back off after a failure: keep the fallback as if it were fresh for
	// retryAfter, so plays don't each wait on a fetch that keeps failing.
	last.Store(&cached{fallback, time.Now().Add(retryAfter - freshFor)})
	return fallback
}

func fetchCalendar(r *http.Request) (snapshot, error) {
	url := dataURL(r)
	if url == "" {
		return snapshot{}, errors.New("no data URL")
	}
	ctx, cancel := context.WithTimeout(r.Context(), fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return snapshot{}, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return snapshot{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return snapshot{}, errors.New(res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return snapshot{}, err
	}
	return parseSnapshot(b)
}

// dataURL picks where to read /live/data from. It trusts the Host header
// only for local servers, so a spoofed Host can't point the fetch elsewhere.
func dataURL(r *http.Request) string {
	if u := os.Getenv("LIVE_DATA_URL"); u != "" {
		return u
	}
	if os.Getenv("VERCEL_ENV") == "production" {
		if h := os.Getenv("VERCEL_PROJECT_PRODUCTION_URL"); h != "" {
			return "https://" + h + "/live/data"
		}
	}
	if h := os.Getenv("VERCEL_URL"); h != "" {
		return "https://" + h + "/live/data"
	}
	host := r.Host
	if strings.HasPrefix(host, "localhost:") || strings.HasPrefix(host, "127.0.0.1:") {
		return "http://" + host + "/live/data"
	}
	return ""
}
