// message is a message about a window, of a kind, with two numbers.
func (x *window) message(w C.Window, kind string, a, b C.long) (e C.XEvent) {
	m := (*C.XClientMessageEvent)(unsafe.Pointer(&e))
	m._type, m.window, m.format = C.ClientMessage, w, 32
	m.message_type = x.atom(kind)
	*(*[2]C.long)(unsafe.Pointer(&m.data)) = [2]C.long{a, b}
	return e
}
