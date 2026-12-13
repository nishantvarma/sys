func (e *editor) searchAgain(forward bool) {
	if e.pat == "" {
		e.msg = "no previous search"
		return
	}
	a, c, ok := findText(e.b, e.head(), e.pat, e.word, forward)
	if !ok {
		e.halt("not found: " + e.pat)
		return
	}
	e.leave()
	e.span(a, c)
}
