func (e *editor) open(above bool) {
	e.snapshot()
	row := e.head().line
	if above {
		row--
	}
	e.startInsert(e.b.openLine(row))
}
