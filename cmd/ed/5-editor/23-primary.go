// primary makes what is selected X's primary selection, as a drag's end does
// in any pane (`doc/design/mouse:/Selected, and copied/`). The error is
// dropped: off X there is none to set.
func (e *editor) primary() {
	if e.caret.anchor == e.caret.head {
		return
	}
	a, c := e.rng()
	tty.Put(tty.Primary, string(e.b.text(a, c)))
}
