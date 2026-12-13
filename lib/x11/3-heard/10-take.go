// take reads the text a paste put on property p, and deletes it, the sign that
// it was read. A program with too much for one message says so (INCR), and
// puts a part there each time the last is gone, then an empty one.
func (x *window) take(p C.Atom) {
	var kind C.Atom
	var format C.int
	var n, more C.ulong
	var data *C.uchar
	C.XGetWindowProperty(x.d, x.w, p, 0, 1<<28, C.True, C.AnyPropertyType,
		&kind, &format, &n, &more, &data)
	text := C.GoStringN((*C.char)(unsafe.Pointer(data)), C.int(n))
	C.XFree(unsafe.Pointer(data))
	switch {
	case kind == x.atom("INCR"):
		x.long = p
		return
	case x.long == p && text != "":
		x.parts += text
		return
	}
	text, x.long, x.parts = x.parts+text, C.None, ""
	if text != "" {
		x.events <- win.Event{Key: &win.Key{Name: tty.KPaste,
			Text: text}}
	}
}
