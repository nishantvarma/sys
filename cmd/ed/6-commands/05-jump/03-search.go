func (e *editor) search() {
	pat, ok := e.prompt("/")
	if !ok || pat == "" {
		return
	}
	e.pat, e.word = pat, false
	e.searchNext()
}
