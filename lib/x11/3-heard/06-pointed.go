// pointed is the mouse after a move, or after a press or a release: X says
// which buttons were down before it, five of them, as lib/win numbers them.
func (x *window) pointed(e *C.XButtonEvent) {
	b := int(e.state >> 8)
	switch e._type {
	case C.ButtonPress:
		b |= 1 << (e.button - 1)
	case C.ButtonRelease:
		b &^= 1 << (e.button - 1)
	}
	x.events <- win.Event{Mouse: &win.Mouse{Held: held(e.state),
		At: image.Pt(int(e.x), int(e.y)), Buttons: b & 31,
		Time: time.Duration(e.time) * time.Millisecond}}
}
