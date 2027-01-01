// asks is a program that asks for its window to have the whole screen or not,
// or to be looked at (EWMH). It is false of any other message.
func (x *window) asks(m *C.XClientMessageEvent) bool {
	a := win.Asked{Slot: int(m.window), What: win.Look}
	how := (*[3]C.long)(unsafe.Pointer(&m.data)) // and then the states
	switch m.message_type {
	case x.atom("_NET_ACTIVE_WINDOW"):
	case x.atom("_NET_WM_STATE"):
		if a.What = win.Ask(how[0]); !slices.Contains(how[1:],
			C.long(x.atom("_NET_WM_STATE_FULLSCREEN"))) {
			return true
		}
	default:
		return false
	}
	if x.frame(a.Slot).w != 0 {
		x.events <- win.Event{Asked: &a}
	}
	return true
}
