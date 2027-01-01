// sized is the window's new size, and nothing where it only moved; or the new
// place of a slot, and each window there then has all of that (fit).
func (x *window) sized(w C.Window, at image.Rectangle) {
	if w != x.w {
		x.at[w] = at
		x.fit(w)
		return
	}
	x.from = at.Min
	if size := at.Size(); size != x.size {
		x.size = size
		x.events <- win.Event{Size: &size}
	}
}
