// manage asks the window manager to add a state to the window, 1, or to turn
// it, 2, as EWMH has it. The window manager keeps the state, and the size that
// a window goes back to from full screen.
func (x *window) manage(how C.long, state string) {
	var e C.XEvent
	m := (*C.XClientMessageEvent)(unsafe.Pointer(&e))
	m._type, m.window, m.format = C.ClientMessage, x.w, 32
	m.message_type = x.atom("_NET_WM_STATE")
	*(*[2]C.long)(unsafe.Pointer(&m.data)) = [2]C.long{how,
		C.long(x.atom(state))}
	C.XSendEvent(x.d, C.XDefaultRootWindow(x.d), C.False,
		C.SubstructureRedirectMask|C.SubstructureNotifyMask, &e)
	C.XFlush(x.d)
}
