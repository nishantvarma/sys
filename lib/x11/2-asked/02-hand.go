func (x *window) Hand(on bool) {
	c := x.arrow
	if on {
		c = x.hand
	}
	C.XDefineCursor(x.d, x.w, c)
	C.XFlush(x.d)
}
