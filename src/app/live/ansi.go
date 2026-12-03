package route

import (
	"fmt"
	"strings"
)

const (
	clear      = "\x1b[2J"
	home       = "\x1b[H"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	reset      = "\x1b[0m"
)

// Site palette (flare-emerald), as 24-bit foreground colours.
var ansiColors = map[string]string{
	"frame": fg(0x5f, 0x8f, 0x7a), // --leaf
	"title": fg(0xf9, 0x79, 0x79), // --flare-wet
	"text":  fg(0xe8, 0xdc, 0xcf), // --paper-warm
	"dim":   fg(0x9b, 0xb5, 0xa8), // --paper-cool
	"l0":    fg(0x14, 0x35, 0x2c), // --shade-mid, no activity
	"l1":    fg(0x3a, 0x66, 0x55),
	"l2":    fg(0x5f, 0x8f, 0x7a), // --leaf
	"l3":    fg(0x9b, 0xb5, 0xa8), // --paper-cool
	"l4":    fg(0xff, 0x6b, 0x7c), // --flare-hot
}

// ansi paints the window with terminal escape codes. It draws the window
// once, then only what changes, moving the cursor to each spot.
//
// Every frame ends in a newline. Terminals line-buffer curl's output, so
// without it frames bunch up unless the client passes -N. Each frame
// positions the cursor itself, so the newline never shows.
type ansi struct{ s screen }

func (ansi) contentType() string { return "text/plain; charset=utf-8" }

func (a ansi) start() string {
	var b strings.Builder
	b.WriteString(hideCursor + clear + home)
	for _, l := range a.s.rows {
		color := ""
		for _, g := range l {
			if c := ansiColors[g.role]; c != color && g.role != "" {
				color = c
				b.WriteString(c)
			}
			if g.hidden() {
				b.WriteRune(' ')
			} else {
				b.WriteRune(g.r)
			}
		}
		b.WriteString(reset + "\n")
	}
	return b.String()
}

func (a ansi) week(week, active int) string {
	var b strings.Builder
	color := ""
	for _, p := range a.s.at(weekTag(week)) {
		g := a.s.glyph(p)
		if c := ansiColors[g.role]; c != color {
			color = c
			b.WriteString(c)
		}
		b.WriteString(cursor(p) + string(g.r))
	}
	b.WriteString(ansiColors["text"] + cursor(a.s.at("n")[0]) + a.s.d.counterText(week+1, active))
	return b.String() + "\n"
}

func (a ansi) char(line, i int) string {
	p := a.s.at(charTag(line, i))[0]
	g := a.s.glyph(p)
	return ansiColors[g.role] + cursor(p) + string(g.r) + "\n"
}

func (a ansi) end() string {
	return reset + cursor([2]int{len(a.s.rows), 0}) + showCursor
}

// cursor moves to a 0-based row and column.
func cursor(p [2]int) string {
	return fmt.Sprintf("\x1b[%d;%dH", p[0]+1, p[1]+1)
}

func fg(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}
