// findChar reads one more key and finds it on the line (findOn), keeping
// it for ; and , to find again.
func (e *editor) findChar(forward, till bool) {
	k, ok := e.ask("find:")
	if !ok || k.Name != "" {
		return
	}
	e.found.r, e.found.forward, e.found.till = k.Rune, forward, till
	e.findOn(e.head(), forward, till)
}
