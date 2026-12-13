// change is c: it cuts the selection and starts to type there. The space at
// its ends stays, a line's indent among it, for it is what parts the words and
// not what is changed; d takes that too.
func (e *editor) change() {
	a, c := e.inner()
	e.b.snapshot(e.caret)
	e.reg = e.b.text(e.rng())
	e.startInsert(e.b.over(a, c, nil))
}
