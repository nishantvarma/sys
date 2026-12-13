// tab turns the frame's tabs to the one shown before, by running fr tab last.
// In a frame ed is the edit tab of the lens view (`doc/design/lens.md`) and
// knows no tabs itself.
func (e *editor) tab() {
	if e.unsaved == "" {
		e.msg = "no tabs outside a frame"
		return
	}
	e.turn("last")
}
