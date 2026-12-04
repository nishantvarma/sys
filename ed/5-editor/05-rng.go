// rng is the runes the selection holds, ordered, both ends in. In normal
// its ends sit on runes, and it holds them and all between, a caret its
// one rune; in insert they sit between runes, as the caret does, and it
// holds what lies between them, the later end stepping back onto the last
// (`design/ed:/in insert the ends/`). A caret there holds none, which a
// caller asks of the ends.
func (e *editor) rng() (pos, pos) {
	a, c := order(e.caret.anchor, e.caret.head)
	if e.mode == e.ins && a != c {
		c = back(e.b, c)
	}
	return a, c
}
