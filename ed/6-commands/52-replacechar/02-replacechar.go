// replaceChar is r: it asks for one key and overwrites every rune the
// selection covers with it.
func (e *editor) replaceChar() {
	k, ok := e.ask("replace:")
	if !ok || k.Name != "" || !unicode.IsPrint(k.Rune) {
		return
	}
	e.mapSel(func(rune) rune { return k.Rune })
}
