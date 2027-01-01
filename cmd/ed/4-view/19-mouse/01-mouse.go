// mouse is the key a mouse report means to ed, and whether it means one.
// The buttons do as in any tab (`doc/design/mouse.md`), but a middle click
// hands the text to the shell (click -a), and the wheel moves three lines. A
// left press is named by those before it (tty.Clicks), and its release is a
// key only where it selected. A move after a double click is no drag, but a
// hand that is not still. A right click is a left one first, so that - comes
// back to its line, but in the selection, which it is of and leaves.
func (v *term) mouse(k tty.Key) (tree.Key, bool) {
	if k.Name == tty.KMouseUp {
		ended := v.selects != ""
		v.selects = ""
		return tree.Key{Name: k.Name}, ended
	}
	switch k.Button {
	case tty.MWheelUp, tty.MWheelDown:
		name := tty.KUp
		if k.Button == tty.MWheelDown {
			name = tty.KDown
		}
		v.t.Feed([]tty.Key{{Name: name}, {Name: name}})
		return tree.Key{Name: name}, true
	case tty.MLeft:
		if name := v.modeWord(k.X, k.Y); name != "" {
			return tree.Key{Name: name}, true
		}
	}
	i, at := v.at(k.X, k.Y)
	if i < 0 {
		return tree.Key{}, false
	}
	id := tree.At(v.last.ID, i+1)
	switch k.Button {
	case tty.MLeft:
		v.selects = v.clicks.Press(k.X, k.Y, time.Now())
		return tree.Key{Name: v.selects, Node: id, At: at}, true
	case tty.MDrag:
		if v.selects == "" {
			v.selects = tty.KDrag
		}
		return tree.Key{Name: tty.KDrag, Node: id, At: at},
			v.selects == tty.KDrag
	case tty.MMiddle:
		plumb(tree.Clicked(v.last, i, at), "-a")
	case tty.MRight:
		plumb(tree.Clicked(v.last, i, at))
		return tree.Key{Node: id, At: at},
			!tree.Inside(v.last, i, at)
	}
	return tree.Key{}, false
}
