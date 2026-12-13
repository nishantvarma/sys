// primary makes what the mouse selected X's primary selection, through the
// view, as in any pane (`doc/design/mouse.md:/## Selected, and copied/`). The
// error is dropped: off X there is none to set.
func (e *editor) primary() {
	if !e.caret.bare() {
		e.ui.Copy(tty.Primary, string(e.b.text(e.rng())))
	}
}
