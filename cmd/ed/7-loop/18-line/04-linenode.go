// lineNode is line i as a node: its text (plain), and runs that mark what the
// selection holds of it and the cursor. A line break selected is a run of its
// own, NL.
func (e *editor) lineNode(i int) *outline.Node {
	line, plain, at := e.b.line(i), e.drew[i].node, -1
	if h := e.head(); h.line == i {
		at = min(h.col, len(line))
	}
	lo, hi, broken := 0, 0, false
	if a, c := e.rng(); !e.caret.bare() && a.line <= i && i <= c.line {
		lo, hi, broken = e.b.held(i, a, c)
	} else if at < 0 {
		return plain
	}
	n := &outline.Node{Kind: plain.Kind, Text: plain.Text}
	ends := []int{lo, hi, at, len(line)}
	slices.Sort(ends)
	start := 0
	for _, end := range ends {
		if end <= start {
			continue
		}
		n.Runs = append(n.Runs, &outline.Node{
			Text: string(line[start:end]),
			Sel:  lo <= start && end <= hi,
			Cur:  start == at,
		})
		start = end
	}
	if at == len(line) {
		n.Runs = append(n.Runs, &outline.Node{Cur: true})
	}
	if broken {
		n.Runs = append(n.Runs, &outline.Node{Text: NL, Sel: true})
	}
	return n
}
