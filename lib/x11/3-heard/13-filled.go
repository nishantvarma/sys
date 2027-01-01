// filled is a window that comes to show in a slot, and has all of it (fit), or
// one that goes.
func (x *window) filled(e *C.XMapEvent) {
	slot := e.event
	in := slices.DeleteFunc(x.others[slot], func(w C.Window) bool {
		return w == e.window
	})
	if e._type == C.MapNotify {
		in = append(in, e.window)
	}
	x.others[slot] = in
	x.fit(slot)
	x.fill(slot)
	x.events <- win.Event{Filled: &win.Filled{Slot: int(slot),
		Now: len(in) > 0}}
}
