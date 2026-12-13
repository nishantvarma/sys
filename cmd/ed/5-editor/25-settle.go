// settle keeps a caret off a line's break in normal, where it sits on a rune.
// A key may leave one there: space after x, an undo of what A typed, or ' to
// a line cut shorter since. A verb would then join the next line on.
func (e *editor) settle() {
	if e.caret.anchor == e.caret.head {
		p := e.b.clamp(e.caret.head, e.mode.pastEnd())
		e.caret.anchor, e.caret.head = p, p
	}
}
