// state says on a window that came by itself whether it is in sight (ICCCM).
func (x *window) state(w C.Window, is C.long) {
	x.set(w, "WM_STATE", x.atom("WM_STATE"), is, C.None)
}
