package route

import (
	"fmt"
	"html"
	"strings"
)

// page paints the same window as streamed HTML, with no JavaScript. The
// whole window ships hidden in the first chunk. Each later frame is a tiny
// <style> block that reveals a week of cells, or a typed character, and
// updates the counter. Browsers apply styles as they arrive.
type page struct{ s screen }

func (page) contentType() string { return "text/html; charset=utf-8" }

const pageHead = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>icyjoseph.dev/live</title>
<style>
:root { color-scheme: dark; }
body {
  margin: 0;
  min-height: 100vh;
  display: grid;
  place-content: center;
  gap: 1.5rem;
  background: #030806;
  color: #e8dccf;
  font: clamp(8px, 2.2vw, 15px) / 1.3 ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
pre { margin: 0; font: inherit; }
.win { position: relative; margin: 0; padding: 0 1ch 0.6em 0; border: 1px solid #5f8f7a; border-radius: 6px; }
.win legend { margin-left: 1ch; padding: 0 1ch; }
.win .foot { position: absolute; left: 2ch; bottom: 0; transform: translateY(50%); padding: 0 1ch; background: #030806; }
.frame, .l2 { color: #5f8f7a; }
.title { color: #f97979; }
.text { color: #e8dccf; }
.dim, .l3 { color: #9bb5a8; }
.l0 { color: #14352c; }
.l1 { color: #3a6655; }
.l4 { color: #ff6b7c; }
.q { display: inline-block; position: relative; width: 1ch; height: 1em; vertical-align: -0.15em; }
.q::after { content: ""; position: absolute; inset: 0.16em 0.08ch; border-radius: 2px; background: currentColor; }
.l0.q::after { inset: 0.4em 0.36ch; border-radius: 50%; }
.h { visibility: hidden; }
@media (prefers-reduced-motion: reduce) { .h { visibility: visible; } }
.hint { margin: 0; text-align: center; color: #9bb5a8; }
.hint code { color: #e8dccf; }
.hint a { color: #f97979; }
.sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
</style>
<body>
`

func (p page) start() string {
	var b strings.Builder
	b.WriteString(pageHead)
	// Box-drawing characters don't line up across browser fonts, so the
	// border is CSS: a fieldset, with the title as its legend. The rows
	// are the terminal layout minus its border.
	b.WriteString(`<fieldset class="win" aria-hidden="true"><legend class="title">icyjoseph.dev/live</legend><pre>`)
	counter := false
	rows := p.s.rows[1 : len(p.s.rows)-1]
	for _, l := range rows {
		l = l[1 : len(l)-1]
		run, runRole := "", ""
		flush := func() {
			if run == "" {
				return
			}
			if runRole == "" {
				b.WriteString(run)
			} else {
				fmt.Fprintf(&b, `<span class="%s">%s</span>`, runRole, run)
			}
			run = ""
		}
		for _, g := range l {
			switch {
			case g.tag == "n":
				// The counter is one empty span; its text comes from #n::after.
				if !counter {
					counter = true
					flush()
					b.WriteString(`<span id="n" class="text"></span>`)
				}
			case g.cell():
				flush()
				class := "q " + g.role
				if g.hidden() {
					class += " h " + g.tag
				}
				fmt.Fprintf(&b, `<i class="%s"></i>`, class)
			case g.hidden():
				flush()
				fmt.Fprintf(&b, `<span class="%s h %s">%s</span>`, g.role, g.tag, html.EscapeString(string(g.r)))
			default:
				if g.role != runRole {
					flush()
					runRole = g.role
				}
				run += html.EscapeString(string(g.r))
			}
		}
		flush()
		b.WriteString("\n")
	}
	d := p.s.d
	foot := strings.TrimSpace(d.totalLabel()) + " ·" + strings.TrimRight(d.asOfLabel(), " ")
	fmt.Fprintf(&b, "</pre><span class=\"foot dim\">%s</span></fieldset>\n", foot)

	summary := fmt.Sprintf("A contribution heatmap of the last 12 months, %s contributions as of %s",
		thousands(d.Total), d.asOf.Format("January 2"))
	fmt.Fprintf(&b, "<p class=\"sr\">%s. %s.</p>\n", summary, html.EscapeString(strings.Join(card, ". ")))
	b.WriteString(`<p class="hint">In a terminal: <code>curl icyjoseph.dev/live</code> · <a href="/">icyjoseph.dev</a></p>` + "\n")
	b.WriteString(p.counter(0, 0))
	return b.String()
}

func (p page) week(week, active int) string {
	return fmt.Sprintf("<style>.%s{visibility:visible}</style>", weekTag(week)) + p.counter(week+1, active)
}

func (p page) char(line, i int) string {
	return fmt.Sprintf("<style>.%s{visibility:visible}</style>\n", charTag(line, i))
}

func (page) end() string { return "</body>\n</html>\n" }

// counter replaces the counter text. Later rules win, so each frame's
// rule overrides the one before.
func (p page) counter(n, active int) string {
	return fmt.Sprintf("<style>#n::after{content:%q}</style>\n", p.s.d.counterText(n, active))
}
