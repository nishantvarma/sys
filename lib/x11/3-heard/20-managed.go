// managed takes what X says to its window manager alone, of the root and of
// the windows that came by themselves, and says whether it was that. A press
// or the pointer in their slots is heard as in any other (inSlot).
func (x *window) managed(kind C.int, at unsafe.Pointer) bool {
	// most of them begin as this: who hears it, and the window it is of
	e := (*C.XUnmapEvent)(at)
	f, onRoot := x.frame(int(e.window)).w, e.event == x.root
	switch in := f != 0 && e.event == f; {
	case kind == C.PropertyNotify: // who has it is the first there
		return x.says(e.event, (*C.XPropertyEvent)(at).atom)
	case kind == C.ClientMessage:
		return x.asks((*C.XClientMessageEvent)(at))
	case kind == C.MapRequest && onRoot:
		x.comes(e.window, false)
	case kind == C.MapRequest && in:
		C.XMapWindow(x.d, e.window)
	case kind == C.ConfigureRequest && (onRoot || in):
		x.wishes((*C.XConfigureRequestEvent)(at))
	case f != 0 && kind == C.DestroyNotify, // before it was in, maybe
		in && kind == C.UnmapNotify:
		x.goes(e.window, f)
		return true
	case kind == C.MapNotify && in:
		x.fit(f)
	case onRoot && (kind == C.FocusIn || kind == C.FocusOut):
		x.focused((*C.XFocusChangeEvent)(at))
	case onRoot && C.XRRUpdateConfiguration((*C.XEvent)(at)) != 0:
		x.covers() // another screen is the primary one, say
	default:
		return onRoot || in
	}
	return true
}
