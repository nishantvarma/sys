// paintLine is line ln drawn w wide, from the window's first visual
// column, tabs run to their stops, the selection on a ground of its own.
func (v *term) paintLine(ln *outline.Node, w int) string {
	runs := ln.Runs
	if len(runs) == 0 {
		runs = []*outline.Node{ln}
	}
	// what is in sight, in pieces by ground and not by run, so that a row
	// is the same wherever the cursor is in it, and is not written again
	type piece struct {
		s   string
		sel bool
	}
	var seen []piece
	vis, end := 0, v.off+w-gutter
	for _, run := range runs {
		for _, r := range run.Text {
			if vis >= end {
				break
			}
			s, n := tty.Shown(r, vis)
			if r == '\n' { // the line break, selected
				s, n = " ", 1
			}
			from := vis
			vis += n
			if vis <= v.off {
				continue
			}
			// a tab or a wide rune across an edge
			if from < v.off || vis > end {
				s = strings.Repeat(" ",
					min(vis, end)-max(from, v.off))
			}
			if k := len(seen); k == 0 || seen[k-1].sel != run.Sel {
				seen = append(seen, piece{"", run.Sel})
			}
			seen[len(seen)-1].s += s
		}
	}
	line, used := blank(gutter), gutter
	for _, p := range seen {
		bg := palette.Ground
		if p.sel {
			bg = palette.Selection
		}
		line += tty.Paint(p.s, palette.Fore, bg, false)
		used += tty.Width(p.s)
	}
	return line + blank(w-used)
}
