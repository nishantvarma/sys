// replaceChar is r: it asks for one key and overwrites the selection with
// it.
func (e *editor) replaceChar() {
	k, ok := e.ask("replace:")
	if !ok || k.Name != "" || unicode.IsControl(k.Rune) {
		return
	}
	e.mapSel(func(rune) rune { return k.Rune })
}
