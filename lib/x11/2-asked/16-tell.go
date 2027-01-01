// tell sends a window a message of ICCCM's.
func (x *window) tell(w C.Window, what string) {
	e := x.message(w, "WM_PROTOCOLS", C.long(x.atom(what)), C.CurrentTime)
	C.XSendEvent(x.d, w, C.False, C.NoEventMask, &e)
}
