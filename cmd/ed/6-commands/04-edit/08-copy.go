// copy puts the selection in reg and, through the view, on X's clipboard.
// The selection stays.
func (e *editor) copy() {
	a, c := e.rng()
	e.reg = e.b.text(a, c)
	if err := e.ui.Copy(string(e.reg)); err != nil {
		e.msg = "not on the clipboard: " + err.Error()
	}
}
