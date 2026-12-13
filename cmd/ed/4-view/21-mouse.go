// mouse is the key a mouse report means to ed, and whether it means one.
// The buttons do as in any pane (`doc/design/mouse.md`), but a double tap is a
// right click, a middle click hands the text to the shell (click -a), and the
// wheel moves three lines. A right click is a left one first, so that - comes
// back to its line, but in the selection, which it is of and leaves. A release
// is a key only as it ends a drag.
func (v *term) mouse(k tty.Key) (outline.Key, bool) {
	if k.Name == tty.KMouseUp {
		ended := v.dragged
		v.dragged = false
		return outline.Key{Name: k.Name}, ended
	}
	switch k.Button {
	case tty.MWheelUp, tty.MWheelDown:
		name := tty.KUp
		if k.Button == tty.MWheelDown {
			name = tty.KDown
		}
		v.t.Feed([]tty.Key{{Name: name}, {Name: name}})
		return outline.Key{Name: name}, true
	case tty.MLeft:
		if name := v.modeWord(k.X, k.Y); name != "" {
			return outline.Key{Name: name}, true
		}
	}
	i, at := v.at(k.X, k.Y)
	if i < 0 {
		return outline.Key{}, false
	}
	id := outline.At(v.last.ID, i+1)
	switch k.Button {
	case tty.MLeft:
		tap := k.X == v.px && k.Y == v.py &&
			time.Since(v.press) < 400*time.Millisecond
		v.press, v.px, v.py, v.dragged = time.Now(), k.X, k.Y, false
		if tap {
			plumb(outline.Clicked(v.last, i, at))
			return outline.Key{}, false
		}
		return outline.Key{Node: id, At: at}, true
	case tty.MDrag:
		v.dragged = true
		return outline.Key{Name: tty.KDrag, Node: id, At: at}, true
	case tty.MMiddle:
		plumb(outline.Clicked(v.last, i, at), "-a")
	case tty.MRight:
		plumb(outline.Clicked(v.last, i, at))
		return outline.Key{Node: id, At: at},
			!outline.Inside(v.last, i, at)
	}
	return outline.Key{}, false
}
