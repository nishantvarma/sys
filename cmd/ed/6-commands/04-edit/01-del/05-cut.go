// cut takes what the selection holds out of the text and returns it, once a
// snapshot owed is taken (pay).
func (e *editor) cut() []rune {
	a, c := e.rng()
	e.pay()
	gone := e.b.cut(a, c)
	e.place(a)
	return gone
}
