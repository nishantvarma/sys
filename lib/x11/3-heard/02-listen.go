// listen makes an event of each thing X says that is one, until the window is
// closed. What it says to its window manager goes another way (managed), and
// so does what it says of a slot (inSlot), and Xlib keeps a key for itself
// that is the start of a letter (letters).
func (x *window) listen() {
	defer close(x.events)
	for e := new(C.XEvent); ; {
		C.XNextEvent(x.d, e)
		at := unsafe.Pointer(e)
		kind, w := *(*C.int)(at), &(*C.XAnyEvent)(at).window
		if kind == C.KeyPress { // on desk too, or on a slot (focus)
			*w = x.w
		}
		if C.XFilterEvent(e, C.None) != 0 {
			if kind == C.KeyPress { // and the next go on
				C.XUngrabKeyboard(x.d, (*C.XKeyEvent)(at).time)
			}
			continue
		}
		if x.root != 0 && x.managed(kind, at) {
			continue
		}
		if *w != x.w && kind != C.MappingNotify {
			x.inSlot(kind, at)
			continue
		}
		switch kind {
		case C.MappingNotify: // another layout, say, has ` elsewhere
			x.keys.Lock()
			C.XRefreshKeyboardMapping((*C.XMappingEvent)(at))
			x.catch()
			x.keys.Unlock()
		case C.KeyPress:
			x.pressed((*C.XKeyEvent)(at))
		case C.ButtonPress, C.ButtonRelease, C.MotionNotify:
			// a move has the parts of a press, but for the button
			p := (*C.XButtonEvent)(at)
			x.pointed(p, p.state)
		case C.FocusIn, C.FocusOut:
			x.focused((*C.XFocusChangeEvent)(at))
		case C.ConfigureNotify, C.CreateNotify: // both begin so
			c := (*C.XConfigureEvent)(at)
			x.sized(c.window, image.Rect(int(c.x), int(c.y),
				int(c.x+c.width), int(c.y+c.height)))
		case C.DestroyNotify: // a slot's, and of all that was there
			w := (*C.XDestroyWindowEvent)(at).window
			delete(x.at, w)
			delete(x.others, w)
			x.fill(w)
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
