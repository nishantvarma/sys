// goes lets go of a window that ended or is no longer shown, and puts it back
// on the screen, for one that hid may show again, but not where another
// program has put it in a window of its own. It comes anew then, even where it
// asked before we knew that it had gone. What its program says itself of its
// hiding is of this one, and not of that (comes).
func (x *window) goes(w, slot C.Window) {
	said := func(kind C.int) bool { // of the slot by now
		var e C.XEvent
		C.XSync(x.d, C.False)
		return C.XCheckTypedWindowEvent(x.d, slot, kind, &e) != 0
	}
	if !said(C.ReparentNotify) {
		at := x.at[slot].Min.Add(x.from)
		C.XReparentWindow(x.d, w, x.root, C.int(at.X), C.int(at.Y))
	}
	C.XRemoveFromSaveSet(x.d, w)
	x.state(w, C.WithdrawnState)
	asks := said(C.MapRequest)
	C.withdrawn(x.d, w)
	x.keys.Lock()
	delete(x.frames, w)
	x.keys.Unlock()
	x.gives(w, C.None)
	C.XDestroyWindow(x.d, slot)
	delete(x.said, w)
	x.old = slices.DeleteFunc(x.old, func(o C.long) bool {
		return o == C.long(w)
	})
	x.lists()
	x.events <- win.Event{Filled: &win.Filled{Slot: int(w)}}
	if asks {
		x.comes(w, false)
	}
}
