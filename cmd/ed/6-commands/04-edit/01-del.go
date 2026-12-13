func (e *editor) del() {
	if e.b.last() == 0 && e.b.lineLen(0) == 0 {
		e.halt("") // an empty text has nothing to take
		return
	}
	a, c := e.rng()
	e.b.snapshot(e.caret)
	e.reg = e.b.cut(a, c)
	e.place(a)
}
