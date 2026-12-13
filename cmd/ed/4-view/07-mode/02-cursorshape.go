// cursorShape is a beam in insert, where the caret sits between runes, and
// a block in normal, where it sits on one.
func cursorShape(name string) string {
	if name == "insert" {
		return tty.CurBeam
	}
	return tty.CurBlock
}
