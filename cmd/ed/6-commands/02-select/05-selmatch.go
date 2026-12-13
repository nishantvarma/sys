func (e *editor) selMatch() {
	if to, ok := e.lands(matchBracket); ok {
		e.span(e.head(), to)
	}
}
