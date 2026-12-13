// give answers a program that asks for what was copied: with the text, which
// it may ask for as UTF-8 or, as st lets it, as a string, or with that it is
// UTF-8 (TARGETS), on a property of its window. None is a no.
func (x *window) give(e *C.XSelectionRequestEvent) {
	utf8, p := x.atom("UTF8_STRING"), e.property
	switch copied, _ := x.copied.Load(e.selection); {
	case e.target == x.atom("TARGETS"):
		C.XChangeProperty(x.d, e.requestor, p, C.XA_ATOM, 32,
			C.PropModeReplace,
			(*C.uchar)(unsafe.Pointer(&utf8)), 1)
	case e.target == utf8, e.target == C.XA_STRING:
		text := append([]byte(copied.(string)), 0)
		C.XChangeProperty(x.d, e.requestor, p, e.target, 8,
			C.PropModeReplace, (*C.uchar)(&text[0]),
			C.int(len(text)-1))
	default:
		p = C.None
	}
	var said C.XEvent
	*(*C.XSelectionEvent)(unsafe.Pointer(&said)) = C.XSelectionEvent{
		_type: C.SelectionNotify, requestor: e.requestor,
		selection: e.selection, target: e.target, property: p,
		time: e.time}
	C.XSendEvent(x.d, e.requestor, C.False, 0, &said)
	C.XFlush(x.d)
}
