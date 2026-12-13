// deleteTo is backspace and delete in insert, and either with ctrl: it deletes
// the selection, or else what motion m crosses, as the arrow that way would.
// It keeps no register. At the text's start or end it does nothing.
func (e *editor) deleteTo(m func(*buffer, pos) pos) {
	if e.caret.bare() {
		e.caret.head = m(e.b, e.head())
	}
	if !e.caret.bare() {
		e.cut()
	}
}
