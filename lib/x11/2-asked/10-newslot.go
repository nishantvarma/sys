// slotted is what is heard of a slot, and crossing the pointer there, which is
// not heard while slots move (place); and asked is what a window that came by
// itself wants to show or to size there, which it has from us alone (managed).
const (
	slotted = C.KeyPressMask | C.FocusChangeMask |
		C.SubstructureNotifyMask
	crossing = C.EnterWindowMask | C.LeaveWindowMask
	asked    = C.SubstructureRedirectMask
)

// newSlot makes a window of ours for others to be in, as tabbed is one, and
// hears what comes there (inSlot). It has its size at once, a point each way
// at the least as X wants, for a program may ask that only as it starts. A
// press there is heard before its program has it (holds). also is what else is
// heard there.
func (x *window) newSlot(size image.Point, also C.long) C.Window {
	w := C.XCreateSimpleWindow(x.d, x.w, 0, 0, C.uint(max(1, size.X)),
		C.uint(max(1, size.Y)), 0, 0, 0)
	C.XSelectInput(x.d, w, slotted|crossing|also)
	for b := C.uint(1); b <= 3; b++ {
		C.XGrabButton(x.d, b, C.AnyModifier, w, C.False,
			C.ButtonPressMask|C.ButtonReleaseMask|
				C.ButtonMotionMask, C.GrabModeSync,
			C.GrabModeAsync, C.None, C.None)
	}
	x.show(w, win.Slot{})
	C.XMapWindow(x.d, w)
	return w
}
