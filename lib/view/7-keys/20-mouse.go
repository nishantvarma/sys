// mouse is a mouse report as the view hears it, once the program asks for the
// mouse (tty.Mouse), the three buttons as in any pane (`doc/design/mouse.md`).
// A left press names what it falls on, and says the key there (spot). A right
// press is enter on it, with the word it fell on in set text (word), and so is
// a double click, for a row has no text to select. It opens what its first
// press named, for a draw between the two may put another thing there. A word
// beside the head is its key alone (aside), once for a double click, which
// would go there and back. A drag is told as it comes on another row, for on
// the row pressed it is a hand that is not still. A middle press hands it to
// the shell (send), and the wheel moves as down and up do. A report is at a
// cell counted from 1, of the whole terminal.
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
	if at.id != "" {
		open.Name, open.Text = tty.KEnter, v.word(x, y)
	}
	switch k.Button {
	case tty.MLeft:
		v.row = y
		switch {
		case v.clicks.Press(x, y, time.Now()) == "":
			v.open = open
			return named, true
		case v.open.Node == "":
			return outline.Key{}, false
		}
		v.clicks = tty.Clicks{} // a third press is a first
		return v.open, true
	case tty.MDrag:
		if y > 0 && v.row > 0 && y != v.row {
			v.row = y
			v.clicks = tty.Clicks{} // the next is a first
			return outline.Key{Name: tty.KDrag, Node: at.id}, true
		}
	case tty.MRight:
		return open, true
	case tty.MMiddle:
		send(at.id)
	}
	return outline.Key{}, false
}
