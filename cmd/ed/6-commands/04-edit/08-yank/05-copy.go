// copy puts the selection in reg and on X's clipboard (clip). The selection
// stays.
func (e *editor) copy() {
	e.reg = e.b.text(e.rng())
	e.clip()
}
