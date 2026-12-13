// rng is the range of runes the selection holds, in order, both ends
// included. In normal the ends sit on runes, so a caret holds the rune
// under it. In insert they sit between runes, so the later end steps back
// onto the last rune held (`doc/design/ed.md:/In insert the ends/`), and a
// caret holds none, which a caller must ask of the ends.
func (e *editor) rng() (pos, pos) {
	a, c := order(e.caret.anchor, e.caret.head)
	if e.mode == insert && a != c {
		c = back(e.b, c)
	}
	return a, c
}
