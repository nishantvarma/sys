// read is the list that a property of a window is, of letters where its format
// is 8, or of numbers where that is 32, and a page of it at the most.
func read[T byte | C.long](x *window, w C.Window, name string,
	format C.int) (all []T) {
	var kind C.Atom
	var is C.int
	var n, more C.ulong
	var data *C.uchar
	C.XGetWindowProperty(x.d, w, x.atom(name), 0, 1024, C.False,
		C.AnyPropertyType, &kind, &is, &n, &more, &data)
	if is == format {
		all = slices.Clone(unsafe.Slice((*T)(unsafe.Pointer(data)), n))
	}
	C.XFree(unsafe.Pointer(data))
	return all
}
