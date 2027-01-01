// covers has the window all over the primary screen, and says its size.
func (x *window) covers() image.Point {
	r := C.primary(x.d)
	C.XMoveResizeWindow(x.d, x.w, C.int(r.x), C.int(r.y), C.uint(r.width),
		C.uint(r.height))
	return image.Pt(int(r.width), int(r.height))
}
