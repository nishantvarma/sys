// draw gives the view an outline: a node per line, named by its address
// path:line, as the lens names lines, so a key or click can name one; and
// the status, ed's message and state. How it looks, and which lines show,
// are the view's.
func (e *editor) draw() {
	a, c := e.rng()
	spans := e.caret.anchor != e.caret.head
	mode := e.mode.name()
	if e.ext {
		mode = "extend"
	}
	state := []string{mode}
	if e.b.dirty {
		state = append(state, "+")
	}
	if e.held {
		state = append(state, "held")
	}
	at := e.where()
	n := &outline.Node{ID: at, Kind: "text", Text: e.b.path}
	for i := range e.b.rows() {
		line := e.lineNode(i, a, c, spans)
		line.ID = outline.At(at, i+1)
		n.Kids = append(n.Kids, line)
	}
	e.ui.Draw(n, e.msg, state)
}
