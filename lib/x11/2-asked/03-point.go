func (x *window) Point(at image.Point) {
	C.XWarpPointer(x.d, C.None, x.w, 0, 0, 0, 0, C.int(at.X), C.int(at.Y))
	C.XFlush(x.d)
}
