package route

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// Inner width of the window, in columns.
	inner = 64
	// Columns before the first week: two of padding plus a weekday label.
	gutter = 6
	// Heat levels, from no activity (0) to the busiest days.
	maxLevel = 4
)

// glyph is one column of the window. role picks the colour. tag marks
// glyphs that the timeline reveals or updates after the first draw:
// "w<week>" for heat cells, "c<line>-<i>" for card characters, and "n"
// for the counter.
type glyph struct {
	r    rune
	role string
	tag  string
}

// screen is the window laid out once, shared by both renderers.
type screen struct {
	rows [][]glyph
	// 0-based row and column of every tagged glyph.
	pos map[string][][2]int
}

func (s screen) at(tag string) [][2]int { return s.pos[tag] }

func (s screen) glyph(p [2]int) glyph { return s.rows[p[0]][p[1]] }

func weekTag(week int) string { return fmt.Sprintf("w%d", week) }

func charTag(line, i int) string { return fmt.Sprintf("c%d-%d", line, i) }

// hidden reports whether a glyph starts out invisible.
func (g glyph) hidden() bool { return g.tag != "" && g.tag != "n" }

// cell reports whether a glyph is a heat cell, drawn as a block.
func (g glyph) cell() bool { return strings.HasPrefix(g.role, "l") }

type line []glyph

func (l *line) add(s, role, tag string) {
	for _, r := range s {
		*l = append(*l, glyph{r, role, tag})
	}
}

// buildScreen lays out the window. footer is the label on the right of
// the bottom border, which differs between terminal and browser.
func buildScreen(footer string) screen {
	var rows []line
	framed := func(content line) {
		l := line{{'│', "frame", ""}}
		l = append(l, content...)
		for len(l) < inner+1 {
			l = append(l, glyph{' ', "", ""})
		}
		l = append(l, glyph{'│', "frame", ""})
		rows = append(rows, l)
	}

	title := " icyjoseph.dev/live "
	var top line
	top.add("╭─", "frame", "")
	top.add(title, "title", "")
	top.add(strings.Repeat("─", inner-1-width(title))+"╮", "frame", "")
	rows = append(rows, top)

	framed(nil)
	var m line
	m.add(months(), "dim", "")
	framed(m)

	days := []string{"", "Mon", "", "Wed", "", "Fri", ""}
	for day := 0; day < 7; day++ {
		var l line
		l.add(fmt.Sprintf("  %-3s ", days[day]), "dim", "")
		for week := range data.Weeks {
			lvl := level(week, day)
			l.add(cellRune(lvl), levelRole(lvl), weekTag(week))
		}
		framed(l)
	}

	framed(nil)
	var legend line
	legend.add("  less ", "dim", "")
	for lvl := 0; lvl <= maxLevel; lvl++ {
		legend.add(cellRune(lvl), levelRole(lvl), "")
	}
	legend.add(" more", "dim", "")
	counter := counterText(0, 0)
	legend.add(strings.Repeat(" ", inner-len(legend)-width(counter)), "", "")
	legend.add(counter, "text", "n")
	framed(legend)

	framed(nil)
	for i, text := range card {
		l := line{{' ', "", ""}, {' ', "", ""}}
		j := 0
		for _, r := range text {
			l = append(l, glyph{r, cardRole(i), charTag(i, j)})
			j++
		}
		framed(l)
	}
	framed(nil)

	left := fmt.Sprintf(" %d ", data.Year)
	if data.Sample {
		left = fmt.Sprintf(" %d · sample data ", data.Year)
	}
	var bottom line
	bottom.add("╰─", "frame", "")
	bottom.add(left, "dim", "")
	if footer == "" {
		bottom.add(strings.Repeat("─", inner-width(left))+"╯", "frame", "")
	} else {
		bottom.add(strings.Repeat("─", inner-2-width(left)-width(footer)), "frame", "")
		bottom.add(footer, "dim", "")
		bottom.add("─╯", "frame", "")
	}
	rows = append(rows, bottom)

	s := screen{pos: map[string][][2]int{}}
	for r, l := range rows {
		s.rows = append(s.rows, l)
		for c, g := range l {
			if g.tag != "" {
				s.pos[g.tag] = append(s.pos[g.tag], [2]int{r, c})
			}
		}
	}
	return s
}

func level(week, day int) int {
	return min(max(data.Weeks[week][day], 0), maxLevel)
}

func levelRole(lvl int) string { return fmt.Sprintf("l%d", lvl) }

func cellRune(lvl int) string {
	if lvl == 0 {
		return "·"
	}
	return "■"
}

func cardRole(i int) string {
	if i == 0 {
		return "text"
	}
	return "dim"
}

func counterText(n, active int) string {
	return fmt.Sprintf("week %2d/%d · %3d active days  ", n, len(data.Weeks), active)
}

// months labels the first week of each month, GitHub style (weeks start on Sunday).
func months() string {
	jan1 := time.Date(data.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	start := jan1.AddDate(0, 0, -int(jan1.Weekday()))
	cols := []rune(strings.Repeat(" ", gutter+len(data.Weeks)))
	last := -1
	for week := range data.Weeks {
		// Label a week by the month of its last day, so partial weeks
		// at a month boundary don't steal the label.
		end := start.AddDate(0, 0, week*7+6)
		if int(end.Month()) == last || end.Year() != data.Year {
			continue
		}
		last = int(end.Month())
		label := []rune(end.Month().String()[:3])
		at := gutter + week
		if at+len(label) > len(cols) {
			break
		}
		copy(cols[at:], label)
	}
	return string(cols)
}

func width(s string) int {
	return utf8.RuneCountInString(s)
}
