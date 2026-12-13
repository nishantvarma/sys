// mouse is a mouse report as the view hears it, once the program asks for the
// mouse (tty.Mouse), the three buttons as in any pane (`doc/design/mouse`). A
// left press names what it falls on (At). A right press, or a second left one
// soon after on the same cell, is enter on it, with the word it fell on in set
// text (word); on the head, whose parts are places, it goes there as a left
// press does. A middle press hands it to the shell (send), and the wheel moves
// as down and up do. A report is at a cell counted from 1, of the whole
// terminal.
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
	if v.region {
		x, y = x-v.x, y-v.y
	}
	id := v.At(x, y)
	if id == "" {
		return outline.Key{}, false
	}
	open := outline.Key{Name: tty.KEnter, Node: id, Text: v.word(x, y)}
	if y == 0 {
		open.Name = ""
	}
	switch k.Button {
	case tty.MLeft:
		tap := x == v.px && y == v.py &&
			time.Since(v.press) < 400*time.Millisecond
		v.press, v.px, v.py = time.Now(), x, y
		if !tap {
			return outline.Key{Node: id}, true
		}
		return open, true
	case tty.MRight:
		return open, true
	case tty.MMiddle:
		send(id)
	}
	return outline.Key{}, false
}
