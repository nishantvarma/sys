// line is ed's paintLine: the gutter, then the text, tabs to their stops,
// the selection and the cursor on grounds of their own; the cursor's
// line as the rest, as on the terminal (`ed/4-view/05-paintline.go`)
func (p *pane) line(i int) *strip {
	n := p.rows[i]
	k := (&strip{}).pad(gutter, "")
	runs := n.Runs
	if len(runs) == 0 {
		runs = []*outline.Node{{Text: n.Text}}
	}
	insert := len(p.state) > 0 && p.state[0] == "insert"
	vis := 0
	put := func(c rune, sel, cursor bool) {
		s := string(c)
		if c == '\t' {
			s = strings.Repeat(" ", 4-vis%4)
		} else if c == '\n' {
			s = " "
		}
		for _, one := range s {
			if vis >= p.off && vis-p.off < p.cols-gutter {
				cell(k, string(one), sel, cursor, insert)
			}
			vis++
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
