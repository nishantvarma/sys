// comes puts a window that asks to show, or was there before us and maybe
// iconified (away), in a slot of its own, out of sight till the picture has a
// place for it, and says so (says). In the save-set it is back on the screen
// if we end, however that is. One may have hid since it asked, and as X had
// nothing to hide then, only its program says so. X does nothing for that
// between our look and the showing.
func (x *window) comes(w C.Window, away bool) {
	var is C.XWindowAttributes
	if x.frame(int(w)).w != 0 ||
		C.XGetWindowAttributes(x.d, w, &is) == 0 ||
		is.override_redirect != 0 {
		return
	}
	C.XGrabServer(x.d)
	if !away && C.withdrawn(x.d, w) != 0 {
		C.XUngrabServer(x.d)
		return
	}
	size := image.Pt(int(is.width), int(is.height))
	slot := x.newSlot(size, asked)
	C.XAddToSaveSet(x.d, w)
	C.XSetWindowBorderWidth(x.d, w, 0)
	C.XSelectInput(x.d, w, C.PropertyChangeMask)
	x.state(w, C.IconicState)
	C.XReparentWindow(x.d, w, slot, 0, 0)
	C.XMapWindow(x.d, w)
	C.XUngrabServer(x.d)
	x.at[slot] = image.Rectangle{Max: size}
	x.others[slot] = []C.Window{w}
	x.keys.Lock()
	x.frames[w] = frame{w: slot}
	x.keys.Unlock()
	x.old = append(x.old, C.long(w))
	x.lists()
	x.said[w] = win.Other{Away: away, Size: size,
		Process: int(C.process(x.d, w))}
	x.says(w, C.None)
}
