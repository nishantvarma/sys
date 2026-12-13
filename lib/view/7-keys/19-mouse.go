// mouse is a mouse report as the view hears it, once the program asks for the
// mouse (tty.Mouse), the three buttons as in any pane (`doc/design/mouse.md`).
// A left press names what it falls on (At). A right press, or a second left
// one soon after on the same cell, is enter on it, with the word it fell on in
// set text (word); on the head, whose parts are places, it goes there as a
// left press does, and a word beside those is its key (aside), once for a
// double press, which would go there and back. A drag is told as it comes on
// another row, for on the row pressed it is a hand that is not still. A middle
// press hands it to the shell (send), and the wheel moves as down and up do. A
// report is at a cell counted from 1, of the whole terminal.
func (v *Term) mouse(k tty.Key) (outline.Key, bool) {
	switch {
	case k.Name == tty.KMouseUp:
		return outline.Key{}, false
	case k.Button == tty.MWheelUp:
		return v.Handle(tty.Key{Name: tty.KUp})
	case k.Button == tty.MWheelDown:
		return v.Handle(tty.Key{Name: tty.KDown})
	}
	x, y := k.X-1, k.Y-1
	at := v.spotAt(x, y)
	named := outline.Key{Name: at.key, Node: at.id}
	if named == (outline.Key{}) {
		return named, false
	}
	open := named
	if y > 0 {
		open.Name, open.Text = tty.KEnter, v.word(x, y)
	}
	switch k.Button {
	case tty.MLeft:
		tap := x == v.px && y == v.py &&
			time.Since(v.press) < 400*time.Millisecond
		v.press, v.px, v.py = time.Now(), x, y
		switch {
		case !tap:
			return named, true
		case at.key != "":
			return outline.Key{}, false
		}
		v.press = time.Time{} // a third press is a first
		return open, true
	case tty.MDrag:
		if y > 0 && v.py > 0 && y != v.py {
			v.py, v.press = y, time.Time{} // the next is a first
			return outline.Key{Name: tty.KDrag, Node: at.id}, true
		}
	case tty.MRight:
		return open, true
	case tty.MMiddle:
		send(at.id)
	}
	return outline.Key{}, false
}
