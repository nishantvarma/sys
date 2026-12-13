// focused is the focus come or gone, but not for as long as another program
// grabs the keys, a window manager for one of its own.
func (x *window) focused(e *C.XFocusChangeEvent) {
	k := win.Key{Name: tty.KFocus}
	if e._type == C.FocusOut {
		k.Name = tty.KBlur
	}
	if e.mode != C.NotifyGrab {
		x.events <- win.Event{Key: &k}
	}
}
