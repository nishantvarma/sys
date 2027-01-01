// embeds says whether a window is made to be in another's, as zathura's is: it
// takes keys, but asks for them by XInput, which its event mask does not tell.
func (x *window) embeds(w C.Window) bool {
	var kind C.Atom
	var bits C.int
	var n, left C.ulong
	var of *C.uchar
	C.XGetWindowProperty(x.d, w, x.atom("_XEMBED_INFO"), 0, 0, C.False,
		C.AnyPropertyType, &kind, &bits, &n, &left, &of)
	C.XFree(unsafe.Pointer(of))
	return kind != C.None
}
