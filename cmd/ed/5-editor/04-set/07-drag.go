// drag moves the head to p, the rune the mouse is dragged onto, while the
// anchor stays where the press put it. In normal the ends sit on runes, so
// p is held and a drag past a line's end stops on its last rune. In insert
// they sit between runes, so the head goes to p's far side from the
// anchor, holding p. A drag in an insert keeps . from typing that insert
// again, since the mouse is no key.
func (e *editor) drag(p pos) {
	e.unkept = e.unkept || e.mode == insert
	if e.mode == insert && !p.less(e.caret.anchor) {
		p.col++
	}
	e.caret.head = e.b.clamp(p, e.mode.pastEnd())
	e.goal = e.caret.head.col
}
