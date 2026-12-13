// selectWith selects from the cursor along motion m; with ext set the
// anchor stays. The head may rest on a line break, so a word hop off a
// line's end selects through it and wraps.
func (e *editor) selectWith(m func(*buffer, pos) pos) {
	from := e.head()
	if !e.ext {
		e.caret.anchor = from
	}
	e.caret.head = e.b.clamp(m(e.b, from), true)
	e.goal = e.caret.head.col
}
