// mouse takes a mouse event on a terminal at cell x, y; was is the buttons
// held before. A program that took the mouse has it, unless shift is held,
// when st keeps it (vt.Mousing). Otherwise a left press gives the eye, and a
// click takes the word there (take); a right press, or a double click
// (again), looks at it, and a middle one hands it to the shell, as on any pane
// (`doc/design/mouse.md`), each in the folder that printed it (folder), on the
// row drawn there, of hist while the view is back. A drag from a left press
// marks the cells it goes over and says nothing; its end makes them X's
// primary selection. A right or a middle press in them takes them all
// (termclicked), and the next press or key clears them.
// The wheel is st's (vt.Wheel), once per notch (notch).
func (v *window) mouse(p *pane, e pointer.Event, was pointer.Buttons, x,
	y int) {
	t, m := p.term, mods(e.Modifiers)
	cols, rows := t.Size()
	x, y = max(0, min(x, cols-1)), max(0, min(y, rows-1))
	switch {
	case e.Kind == pointer.Scroll && e.Scroll.Y != 0:
		if p.notch(e.Scroll.Y, e.Time) {
			t.Wheel(e.Scroll.Y < 0, x, y, m)
		}
		return
	case e.Kind == pointer.Scroll:
		return
	}
	if t.Mousing(m) {
		switch e.Kind {
		case pointer.Press:
			v.s.focusOn(p)
			t.Press(button(e.Buttons&^was), x, y, m)
		case pointer.Release:
			t.Release(button(was&^e.Buttons), x, y, m)
		case pointer.Move, pointer.Drag:
			t.Move(x, y, m)
		}
		return
	}
	at := image.Pt(x, y-t.Back())
	ended := e.Kind == pointer.Release && button(was&^e.Buttons) == 1
	switch {
	case e.Kind == pointer.Drag && len(p.mark) > 0 &&
		(len(p.mark) == 2 || at != p.mark[0]):
		p.mark = []image.Point{p.mark[0], at}
	case ended && len(p.mark) == 2:
		go tty.Put(tty.Primary, marks(t, p.mark))
	case ended && len(p.mark) == 1:
		p.mark = nil
		v.took = v.s.take(p, at)
	}
	if e.Kind != pointer.Press {
		return
	}
	word, dir := termclicked(t, p.mark, at), v.s.folder(p)
	p.mark = nil
	b := button(e.Buttons &^ was)
	if b == 1 && v.again(at, e.Time) {
		b = 3
	}
	switch b {
	case 1:
		p.mark = []image.Point{at}
		v.s.focusOn(p)
	case 2:
		v.s.handon(word, dir)
	case 3:
		v.lookat(word, dir)
	}
}
