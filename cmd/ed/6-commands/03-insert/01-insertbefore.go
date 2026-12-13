func (e *editor) insertBefore() {
	a, _ := e.rng()
	e.insertAt(a)
}
