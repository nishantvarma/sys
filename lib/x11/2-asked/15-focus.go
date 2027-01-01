// focus gives X's focus, where that is ours, to the window in the slot that
// has the keys, or to desk where none there takes them. One that takes it by
// itself is told that it may (ICCCM, input focus), and as the window manager
// we say on the root who has it. It is called with keys locked, as catch and
// goOn are.
func (x *window) focus() {
	if !x.ours {
		return
	}
	C.XSetInputFocus(x.d, cmp.Or(x.takes[x.has], x.desk),
		C.RevertToParent, C.CurrentTime)
	f := x.frames[x.has]
	if f.told {
		x.tell(x.has, "WM_TAKE_FOCUS")
	}
	if x.root != 0 {
		on := C.long(0)
		if f.w != 0 {
			on = C.long(x.has)
		}
		x.set(x.root, "_NET_ACTIVE_WINDOW", C.XA_WINDOW, on)
	}
}
