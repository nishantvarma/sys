// inSlot takes what X says of a slot, or of a window there, which is another
// program's. One that is made there is shown, for an XEmbed client waits for
// that, and one that gives itself a size gets the slot's again (fit). It may
// say only after that it takes keys (embeds), by a property.
func (x *window) inSlot(kind C.int, at unsafe.Pointer) {
	switch kind {
	case C.ButtonPress, C.ButtonRelease, C.MotionNotify:
		p := (*C.XButtonEvent)(at)
		x.pointed(p, p.state)
	case C.EnterNotify, C.LeaveNotify:
		x.crossed((*C.XCrossingEvent)(at))
	case C.FocusIn:
		x.focused((*C.XFocusChangeEvent)(at))
	case C.CreateNotify:
		w := (*C.XCreateWindowEvent)(at).window
		C.XSelectInput(x.d, w, C.PropertyChangeMask)
		C.XMapWindow(x.d, w)
	case C.PropertyNotify:
		for slot, in := range x.others {
			if slices.Contains(in, (*C.XAnyEvent)(at).window) {
				x.fill(slot)
			}
		}
	case C.MapNotify, C.UnmapNotify: // both begin so
		x.filled((*C.XMapEvent)(at))
	case C.ConfigureNotify:
		x.fit((*C.XConfigureEvent)(at).event)
	}
}
