// set puts a list of numbers on a window, as a property.
func (x *window) set(w C.Window, name string, kind C.Atom, to ...C.long) {
	n := len(to)
	to = append(to, 0) // for an empty one has no first
	C.XChangeProperty(x.d, w, x.atom(name), kind, 32, C.PropModeReplace,
		(*C.uchar)(unsafe.Pointer(&to[0])), C.int(n))
}
