// focused is X's focus come to our window, to a slot or to the root, or gone;
// but not for as long as a program grabs the keys, or we do. It is to be in
// the slot that has the keys (Keys), or on desk: where it rests on our window
// or on a slot itself, or is in another slot, it goes there (focus). Under a
// window manager it is ours to give only while it is here.
func (x *window) focused(e *C.XFocusChangeEvent) {
	came, how := e._type == C.FocusIn, e.detail
	if e.mode == C.NotifyGrab || e.mode == C.NotifyUngrab {
		return
	}
	in := how == C.NotifyVirtual || how == C.NotifyNonlinearVirtual
	x.keys.Lock()
	news := e.window == x.w && how != C.NotifyInferior
	if news {
		x.ours = x.root != 0 || came && how != C.NotifyPointer
	}
	has := cmp.Or(x.frames[x.has].w, x.has)
	if right := in && (e.window == x.w || e.window == x.root ||
		e.window == has); came && !right && how != C.NotifyPointer {
		x.focus()
	}
	x.keys.Unlock()
	if k := (win.Key{Name: tty.KBlur}); news {
		if came {
			k.Name = tty.KFocus
		}
		x.events <- win.Event{Key: &k}
	}
}
