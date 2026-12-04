// copy puts the selection into reg, and mirrors it to X's clipboard by
// way of the view, which knows how its screen reaches it, and says when
// it cannot. The selection stays, as a plain editor's copy leaves it.
func (e *editor) copy() {
	a, c := e.rng()
	e.reg = e.b.text(a, c)
	if err := e.ui.Copy(string(e.reg)); err != nil {
		e.msg = "not on the clipboard: " + err.Error()
	}
}
