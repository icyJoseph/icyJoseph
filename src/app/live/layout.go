package route

import (
	"fmt"
	"strings"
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

// screen is the window laid out for one snapshot, shared by both renderers.
type screen struct {
	d    snapshot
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

// Labels for the window's borders.
func (d snapshot) asOfLabel() string {
	return " as of " + d.asOf.Format("Jan 2") + " "
}

func (d snapshot) totalLabel() string {
	return fmt.Sprintf(" last 12 months · %s contributions ", thousands(d.Total))
}

// buildScreen lays out the window for d. footer is the label on the right
// of the bottom border, which only the terminal shows.
func buildScreen(d snapshot, footer string) screen {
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

	title, asOf := " icyjoseph.dev/live ", d.asOfLabel()
	var top line
	top.add("╭─", "frame", "")
	top.add(title, "title", "")
	top.add(strings.Repeat("─", inner-2-width(title)-width(asOf)), "frame", "")
	top.add(asOf, "dim", "")
	top.add("─╮", "frame", "")
	rows = append(rows, top)

	framed(nil)
	var m line
	m.add(d.months(), "dim", "")
	framed(m)

	days := []string{"", "Mon", "", "Wed", "", "Fri", ""}
	for day := 0; day < 7; day++ {
		var l line
		l.add(fmt.Sprintf("  %-3s ", days[day]), "dim", "")
		for week := range d.Weeks {
			lvl := d.level(week, day)
			if lvl < 0 {
				// Outside the window, such as days after today.
				l.add(" ", "", "")
				continue
			}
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
	counter := d.counterText(0, 0)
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

	left := d.totalLabel()
	var bottom line
	bottom.add("╰─", "frame", "")
	bottom.add(left, "dim", "")
	if footer == "" {
		bottom.add(strings.Repeat("─", inner-1-width(left))+"╯", "frame", "")
	} else {
		bottom.add(strings.Repeat("─", inner-2-width(left)-width(footer)), "frame", "")
		bottom.add(footer, "dim", "")
		bottom.add("─╯", "frame", "")
	}
	rows = append(rows, bottom)

	s := screen{d: d, pos: map[string][][2]int{}}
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

// level is a day's heat level, or -1 outside the window.
func (d snapshot) level(week, day int) int {
	return min(d.Weeks[week][day], maxLevel)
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

func (d snapshot) counterText(n, active int) string {
	return fmt.Sprintf("week %2d/%d · %3d active days  ", n, len(d.Weeks), active)
}

// months labels each week whose Sunday starts a new month, GitHub style.
// A label too close to the next one is dropped, so a partial first month
// gives way to the full month after it.
func (d snapshot) months() string {
	var starts []int
	for week := range d.Weeks {
		sunday := d.start.AddDate(0, 0, week*7)
		if week == 0 || sunday.AddDate(0, 0, -7).Month() != sunday.Month() {
			starts = append(starts, week)
		}
	}
	cols := []rune(strings.Repeat(" ", gutter+len(d.Weeks)))
	for i, week := range starts {
		if i+1 < len(starts) && starts[i+1]-week < 4 {
			continue
		}
		label := []rune(d.start.AddDate(0, 0, week*7).Month().String()[:3])
		if at := gutter + week; at+len(label) <= len(cols) {
			copy(cols[at:], label)
		}
	}
	return string(cols)
}

func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func width(s string) int {
	return utf8.RuneCountInString(s)
}
