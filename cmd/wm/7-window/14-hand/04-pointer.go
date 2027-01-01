// pointer is how the pointer looks: as what the hand does, or else as what a
// left press there would do.
func (v *window) pointer() win.Shape {
	h := v.hand
	if h == nil && v.held == nil {
		h = v.taken(1)
	}
	if h == nil {
		return win.Arrow
	}
	return h.shape
}
