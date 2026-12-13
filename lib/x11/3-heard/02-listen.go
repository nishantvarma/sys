// listen makes an event of each thing X says that is one, until the window is
// closed. Xlib keeps a key for itself that is the start of a letter (letters).
func (x *window) listen() {
	defer close(x.events)
	for e := new(C.XEvent); ; {
		C.XNextEvent(x.d, e)
		if C.XFilterEvent(e, C.None) != 0 {
			continue
		}
		at := unsafe.Pointer(e)
		switch kind := *(*C.int)(at); kind {
		case C.KeyPress:
			x.pressed((*C.XKeyEvent)(at))
		case C.ButtonPress, C.ButtonRelease, C.MotionNotify:
			// a move has the parts of a press, but for the button
			x.pointed((*C.XButtonEvent)(at))
		case C.FocusIn, C.FocusOut:
			x.focused((*C.XFocusChangeEvent)(at))
		case C.ConfigureNotify:
			c := (*C.XConfigureEvent)(at)
			x.sized(image.Pt(int(c.width), int(c.height)))
		case C.Expose: // what was shown is lost
			size := x.size
			x.events <- win.Event{Size: &size}
		case C.SelectionRequest:
			x.give((*C.XSelectionRequestEvent)(at))
		case C.SelectionNotify: // and a long one cut off is over
			x.long, x.parts = C.None, ""
			x.take((*C.XSelectionEvent)(at).property)
		case C.PropertyNotify:
			p := (*C.XPropertyEvent)(at)
			if p.state == C.PropertyNewValue && p.atom == x.long {
				x.take(p.atom)
			}
		case C.ClientMessage:
			m := (*C.XClientMessageEvent)(at)
			if *(*C.Atom)(unsafe.Pointer(&m.data)) ==
				x.atom("WM_DELETE_WINDOW") {
				return
			}
		}
	}
}
