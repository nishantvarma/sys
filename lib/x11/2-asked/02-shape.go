func (x *window) Shape(s win.Shape) {
	C.XDefineCursor(x.d, x.w, x.shapes[s])
	C.XFlush(x.d)
}
