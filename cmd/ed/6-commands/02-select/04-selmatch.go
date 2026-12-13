func (e *editor) selMatch() {
	if to, ok := e.lands(match); ok {
		e.span(e.head(), to)
	}
}
