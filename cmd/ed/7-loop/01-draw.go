// draw gives the view the text: a node per line (lineNode), which a key or a
// click names by the text's path and the line's place, path:line, as the lens
// names lines; and the status, ed's message and state, with how many lines are
// selected. How it looks, and which lines show, are the view's.
func (e *editor) draw() {
	a, c := e.rng()
	spans := !e.caret.bare()
	mode := e.mode.name()
	if e.ext {
		mode = "extend"
	}
	state := []string{mode}
	if e.recording {
		state = append(state, "recording")
	}
	if e.b.dirty {
		state = append(state, "+")
	}
	if e.b.bound {
		state = append(state, "read-only")
	}
	if e.held {
		state = append(state, "held")
	}
	if n := c.line - a.line + 1; n > 1 {
		state = append(state, fmt.Sprintf("%d lines", n))
	}
	e.plain()
	n := &outline.Node{ID: e.where(), Kind: "text", Text: e.b.path}
	for i := range e.drew {
		n.Kids = append(n.Kids, e.lineNode(i, a, c, spans))
	}
	e.ui.Draw(n, e.msg, state)
}
