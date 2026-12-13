// Draw shows n as ed's screen (render).
func (v *term) Draw(n *outline.Node, status string, state []string) {
	w, h := v.t.Size()
	v.last, v.mode = n, state[0]
	v.t.Frame(v.render(n, status, state, w, h))
}
