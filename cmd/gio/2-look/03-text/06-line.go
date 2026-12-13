// line is line i as ed's paintLine draws it (`cmd/ed/4-view/05-paintline.go`):
// the gutter, then the text with tabs to their stops and a wide rune two
// columns. The cursor's line looks like the rest, as on the terminal.
func (p *pane) line(i int) *strip {
	n := p.rows[i]
	k := (&strip{}).pad(gutter, "")
	runs := n.Runs
	if len(runs) == 0 {
		runs = []*outline.Node{{Text: n.Text}}
	}
	insert := len(p.state) > 0 && p.state[0] == "insert"
	vis, end := 0, p.off+p.cols-gutter
	put := func(c rune, sel, cursor bool) {
		s := string(c)
		if c == '\t' {
			s = strings.Repeat(" ", 4-vis%4)
		} else if c == '\n' {
			s = " "
		}
		for _, one := range s {
			// a wide rune half past an edge shows as a blank
			w := max(1, tty.Width(string(one)))
			switch min(vis+w, end) - max(vis, p.off) { // in sight
			case w:
				cell(k, string(one), sel, cursor, insert)
			case 1:
				cell(k, " ", sel, cursor, insert)
			}
			vis += w
			cursor = false
		}
	}
	for _, r := range runs {
		cs := []rune(r.Text)
		if r.Cur && len(cs) == 0 {
			cs = []rune{' '}
		}
		for j, c := range cs {
			put(c, r.Sel, r.Cur && j == 0)
		}
	}
	return k.pad(p.cols, "")
}
