// sized is a new size, and none where the window only moved.
func (x *window) sized(size image.Point) {
	if size != x.size {
		x.size = size
		x.events <- win.Event{Size: &size}
	}
}
