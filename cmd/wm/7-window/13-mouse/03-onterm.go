// onTerm takes the mouse at cell x, y of terminal p; down is the button it
// pressed, and up the one it let go. The wheel is st's (vt.Wheel). A press on
// the edge holds the mark there till it lets go (slide). A program that took
// the mouse has the rest, unless shift is held, when st keeps it (vt.Mousing),
// and else it is the cells' (onCells), on the row drawn there, of hist while
// the view is back.
func (v *window) onTerm(p *program, m win.Mouse, down, up, x, y int) {
	t, held := p.term, mods(m.Held)
	cols, rows := t.Size()
	x, y = max(0, min(x, cols-1)), max(0, min(y, rows-1))
	if down > 0 && down <= 3 {
		v.held, v.slides = p, v.onEdge(p)
	}
	switch {
	case down > 3:
		t.Wheel(down == 4, x, y, held)
	case v.slides:
		v.slide(p)
		v.slides = up == 0
	case !t.Mousing(held):
		v.onCells(p, m, down, up, image.Pt(x, y-t.Back()))
	case down > 0:
		v.s.front(p)
		t.Press(down, x, y, held)
	case up > 0:
		t.Release(up, x, y, held)
	default:
		t.Move(x, y, held)
	}
}
