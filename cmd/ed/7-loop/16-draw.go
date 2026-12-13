// draw gives the view the text: a node per line (lineNode), which a key or a
// click names by the text's path and the line's place, path:line, as the lens
// names lines; and the status, ed's message and state. How it looks, and which
// lines show, are the view's.
func (e *editor) draw() {
	e.plain()
	n := &outline.Node{ID: e.where(), Kind: "text", Text: e.b.path}
	for i := range e.drew {
		n.Kids = append(n.Kids, e.lineNode(i))
	}
	e.ui.Draw(n, e.msg, e.state())
}
