// drag moves the selection's head to p, the rune the mouse drags onto, its
// anchor staying where the press put the caret. It selects as a motion
// does, in the mode it finds, its ends where the mode's caret sits: in
// normal on runes, so p is held and a drag past a line's end stops on its
// last; in insert between them, so the head goes to p's far side from the
// anchor, holding p, and past a line's end to that end, as in any editor.
// In normal the selection is the verbs', and insert is only i's, or a
// click on the mode's word. A drag in an insert makes that insert one .
// cannot type again, for the mouse is no key.
func (e *editor) drag(p pos) {
	e.unkept = e.unkept || e.mode == e.ins
	if e.mode == e.ins && !p.less(e.caret.anchor) {
		p.col++
	}
	e.caret.head = e.b.clamp(p, e.mode.pastEnd())
	e.goal = e.caret.head.col
}
