package route

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxDuration caps the request in seconds. The animation runs for about 4s.
const MaxDuration = 15

const (
	clear      = "\x1b[2J"
	home       = "\x1b[H"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	reset      = "\x1b[0m"

	weekDelay = 35 * time.Millisecond
	charDelay = 14 * time.Millisecond
	lineDelay = 140 * time.Millisecond
	holdDelay = 470 * time.Millisecond

	// Inner width of the window, in terminal columns.
	inner = 64
	// Columns before the first week: two of padding plus a weekday label.
	gutter = 6
)

// Site palette (flare-emerald), as 24-bit foreground colours.
var (
	frameColor = fg(0x5f, 0x8f, 0x7a) // --leaf
	titleColor = fg(0xf9, 0x79, 0x79) // --flare-wet
	textColor  = fg(0xe8, 0xdc, 0xcf) // --paper-warm
	dimColor   = fg(0x9b, 0xb5, 0xa8) // --paper-cool
	levels     = []string{
		fg(0x14, 0x35, 0x2c), // --shade-mid, no activity
		fg(0x3a, 0x66, 0x55),
		fg(0x5f, 0x8f, 0x7a), // --leaf
		fg(0x9b, 0xb5, 0xa8), // --paper-cool
		fg(0xff, 0x6b, 0x7c), // --flare-hot
	}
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

func GET(w http.ResponseWriter, r *http.Request) {
	if !isTerminal(r.UserAgent()) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "try: curl icyjoseph.dev/live")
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
	// Every frame ends in a newline. Terminals line-buffer curl's output, so
	// without it frames bunch up unless the client passes -N. Each frame
	// positions the cursor itself, so the newline never shows.
	frame := func(s string, d time.Duration) bool {
		if _, err := fmt.Fprint(w, s+"\n"); err != nil {
			return false
		}
		flusher.Flush()
		return pause(ctx, d)
	}

	// Draw the empty window once, then paint only what changes: one column
	// of cells per week, the counter, and each typed character.
	if !frame(hideCursor+clear+home+window(0, nil), 0) {
		return
	}
	defer fmt.Fprint(w, reset+at(bottomRow+1, 1)+showCursor)

	active := 0
	for week := range data.Weeks {
		var b strings.Builder
		color := ""
		for day := 0; day < 7; day++ {
			lvl := level(week, day)
			if lvl > 0 {
				active++
			}
			if levels[lvl] != color {
				color = levels[lvl]
				b.WriteString(color)
			}
			b.WriteString(at(dayRow+day, 2+gutter+week) + cell(lvl))
		}
		counter := counterText(week+1, active)
		b.WriteString(textColor + at(legendRow, 2+inner-width(counter)) + counter)
		if !frame(b.String(), weekDelay) {
			return
		}
	}

	for i, line := range card {
		if !pause(ctx, lineDelay) {
			return
		}
		col := 4
		for _, c := range line {
			if !frame(cardColor(i)+at(cardRow+i, col)+string(c), charDelay) {
				return
			}
			col++
		}
	}
	pause(ctx, holdDelay)
}

// Screen rows (1-based) of the parts that change after the first draw.
const (
	dayRow    = 4
	legendRow = dayRow + 8
	cardRow   = legendRow + 2
)

var bottomRow = cardRow + len(card) + 1

// at moves the cursor to a 1-based row and column.
func at(row, col int) string {
	return fmt.Sprintf("\x1b[%d;%dH", row, col)
}

func level(week, day int) int {
	return min(max(data.Weeks[week][day], 0), len(levels)-1)
}

func cell(lvl int) string {
	if lvl == 0 {
		return "·"
	}
	return "■"
}

func counterText(n, active int) string {
	return fmt.Sprintf("week %2d/%d · %3d active days  ", n, len(data.Weeks), active)
}

func cardColor(i int) string {
	if i == 0 {
		return textColor
	}
	return dimColor
}

// window renders the whole frame: heatmap with the first n weeks drawn,
// a legend and counter, and the card lines typed so far.
func window(n int, typed []string) string {
	var b strings.Builder

	title := " icyjoseph.dev/live "
	b.WriteString(frameColor + "╭─" + titleColor + title + frameColor)
	b.WriteString(strings.Repeat("─", inner-1-width(title)) + "╮" + reset + "\n")

	row(&b, "", 0)
	row(&b, dimColor+months(), gutter+len(data.Weeks))

	days := []string{"", "Mon", "", "Wed", "", "Fri", ""}
	active := 0
	for day := 0; day < 7; day++ {
		var line strings.Builder
		line.WriteString(dimColor + fmt.Sprintf("  %-3s ", days[day]))
		for week := 0; week < len(data.Weeks); week++ {
			if week >= n {
				line.WriteString(" ")
				continue
			}
			lvl := level(week, day)
			if lvl > 0 {
				active++
			}
			line.WriteString(levels[lvl] + cell(lvl))
		}
		row(&b, line.String(), gutter+len(data.Weeks))
	}

	row(&b, "", 0)
	var legend strings.Builder
	legend.WriteString(dimColor + "  less ")
	for i, c := range levels {
		legend.WriteString(c + cell(i))
	}
	legend.WriteString(dimColor + " more")
	counter := counterText(n, active)
	gap := inner - 17 - width(counter)
	legend.WriteString(strings.Repeat(" ", gap) + textColor + counter)
	row(&b, legend.String(), inner)

	row(&b, "", 0)
	for i := range card {
		line := ""
		if i < len(typed) {
			line = typed[i]
		}
		row(&b, cardColor(i)+"  "+line, 2+width(line))
	}
	row(&b, "", 0)

	left := fmt.Sprintf(" %d ", data.Year)
	if data.Sample {
		left = fmt.Sprintf(" %d · sample data ", data.Year)
	}
	right := " ctrl-c to quit "
	b.WriteString(frameColor + "╰─" + dimColor + left + frameColor)
	b.WriteString(strings.Repeat("─", inner-2-width(left)-width(right)))
	b.WriteString(dimColor + right + frameColor + "─╯" + reset + "\n")

	return b.String()
}

// row writes one line of the window. visible is the column width of content
// without its colour codes, so the right border lines up.
func row(b *strings.Builder, content string, visible int) {
	pad := max(inner-visible, 0)
	b.WriteString(frameColor + "│" + reset + content + reset)
	b.WriteString(strings.Repeat(" ", pad) + frameColor + "│" + reset + "\n")
}

// months labels the first week of each month, GitHub style (weeks start on Sunday).
func months() string {
	jan1 := time.Date(data.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	start := jan1.AddDate(0, 0, -int(jan1.Weekday()))
	cols := []rune(strings.Repeat(" ", gutter+len(data.Weeks)))
	last := -1
	for week := 0; week < len(data.Weeks); week++ {
		// Label a week by the month of its last day, so partial weeks
		// at a month boundary don't steal the label.
		m := start.AddDate(0, 0, week*7+6).Month()
		if int(m) == last || start.AddDate(0, 0, week*7+6).Year() != data.Year {
			continue
		}
		last = int(m)
		label := []rune(m.String()[:3])
		at := gutter + week
		if at+len(label) > len(cols) {
			break
		}
		copy(cols[at:], label)
	}
	return string(cols)
}

func fg(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func width(s string) int {
	return utf8.RuneCountInString(s)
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
