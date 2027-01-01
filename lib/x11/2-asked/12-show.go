// show puts the window of a slot where that is, and cuts out of it what lies
// over it, for X has a window above all that we draw. What is left is asked
// for at once, as X would show each step of it. That may be nothing, as it is
// of one out of sight, which stays where it was: X takes the focus from a
// window that it does not show, and gives it none.
func (x *window) show(w C.Window, s win.Slot) {
	left, over := C.XCreateRegion(), C.XCreateRegion()
	add := func(to C.Region, r image.Rectangle) {
		r = r.Sub(s.At.Min)
		C.XUnionRectWithRegion(&C.XRectangle{C.short(r.Min.X),
			C.short(r.Min.Y), C.ushort(r.Dx()), C.ushort(r.Dy())},
			to, to)
	}
	add(left, s.At)
	for _, r := range s.Over {
		add(over, r)
	}
	C.XSubtractRegion(left, over, left)
	if !s.At.Empty() {
		C.XMoveResizeWindow(x.d, w, C.int(s.At.Min.X),
			C.int(s.At.Min.Y), C.uint(s.At.Dx()),
			C.uint(s.At.Dy()))
	}
	C.XShapeCombineRegion(x.d, w, C.ShapeBounding, 0, 0, left, C.ShapeSet)
	C.XDestroyRegion(left)
	C.XDestroyRegion(over)
}
