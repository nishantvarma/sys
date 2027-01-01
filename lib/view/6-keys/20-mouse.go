// mouse is a mouse report as the view hears it, once the program asks for the
// mouse (tty.Mouse), the three buttons as in any tab (`doc/design/mouse.md`).
// A left press names what it falls on, and says the key there (spot). A right
// press is enter on it, with the word it fell on in set text (word), and so is
// a double click, for a row has no text to select. It opens what its first
// press named, for a draw between the two may put another thing there. A word
// beside the head is its key alone (aside), once for a double click, which
// would go there and back. A drag is told as it comes on another row, for on
// the row pressed it is a hand that is not still. A middle press hands the
// word, or the row (Named), to the shell at its prompt, and does not wait; the
// wheel moves as down and up do. A report is at a cell counted from 1, of the
// whole terminal.
func (v *Term) mouse(k tty.Key) (tree.Key, bool) {
	switch {
	case k.Name == tty.KMouseUp:
		return tree.Key{}, false
	case k.Button == tty.MWheelUp:
		return v.Handle(tty.Key{Name: tty.KUp})
	case k.Button == tty.MWheelDown:
		return v.Handle(tty.Key{Name: tty.KDown})
	}
	x, y := k.X-1, k.Y-1
	at := v.spotAt(x, y)
	named := tree.Key{Name: at.key, Node: at.id}
	if named == (tree.Key{}) {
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
			return tree.Key{}, false
		}
		v.clicks = tty.Clicks{} // a third press is a first
		return v.open, true
	case tty.MDrag:
		if y > 0 && v.row > 0 && y != v.row {
			v.row = y
			v.clicks = tty.Clicks{} // the next is a first
			return tree.Key{Name: tty.KDrag, Node: at.id}, true
		}
	case tty.MRight:
		return open, true
	case tty.MMiddle:
		if name := v.Named(x, y); name != "" {
			tree.Start(exec.Command("click", "-a", name))
		}
	}
	return tree.Key{}, false
}
