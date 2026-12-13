// selectAll is % and ctrl-a.
func (e *editor) selectAll() { e.selectLines(0, e.b.last()) }
