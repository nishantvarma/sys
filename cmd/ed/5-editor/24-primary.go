// primary makes what is selected X's primary selection, as a drag's end does
// in any pane (`doc/design/mouse.md:/Selected, and copied/`). The error is
// dropped: off X there is none to set.
func (e *editor) primary() {
	if e.caret.bare() {
		return
	}
	a, c := e.rng()
	tty.Put(tty.Primary, string(e.b.text(a, c)))
}
