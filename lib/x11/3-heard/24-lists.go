// lists says on the root which windows there are, the oldest first (EWMH).
func (x *window) lists() {
	x.set(x.root, "_NET_CLIENT_LIST", C.XA_WINDOW, x.old...)
}
