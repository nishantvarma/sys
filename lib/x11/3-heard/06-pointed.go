// pointed is the mouse after a move, or after a press or a release, on our
// window or on a slot, and state the keys and the buttons that were down
// before it, five of them, as lib/win numbers them. One that went down on
// another program's window is not ours, though that is gone since.
func (x *window) pointed(e *C.XButtonEvent, state C.uint) {
	if e._type == C.ButtonPress {
		x.holds(e.time, e.window != x.w)
	}
	x.keys.Lock()
	b := int(state>>8) & x.down
	switch e._type {
	case C.ButtonPress:
		b |= 1 << (e.button - 1)
	case C.ButtonRelease:
		b &^= 1 << (e.button - 1)
	}
	x.down = b
	x.keys.Unlock()
	x.events <- win.Event{Mouse: &win.Mouse{Held: held(state),
		At:      image.Pt(int(e.x), int(e.y)).Add(x.at[e.window].Min),
		Buttons: b & 31,
		Time:    time.Duration(e.time) * time.Millisecond}}
}
