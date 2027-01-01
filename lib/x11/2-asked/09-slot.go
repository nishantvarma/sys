// Slot makes a place for a program to show a window in by itself. Its number
// is Xlib's to give, so nothing is waited for.
func (x *window) Slot(size image.Point) int {
	w := x.newSlot(size, 0)
	C.XFlush(x.d)
	x.slots[w], x.made[w] = win.Slot{}, true
	return int(w)
}
