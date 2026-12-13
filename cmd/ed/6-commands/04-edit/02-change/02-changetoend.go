func (e *editor) changeToEnd() {
	if e.selToEnd() {
		e.change()
		return
	}
	e.snapshot()
	e.startInsert(e.head())
}
