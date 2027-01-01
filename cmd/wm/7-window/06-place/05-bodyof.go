// bodyOf is where program p is drawn, which is nowhere while it is out of
// sight, and all over while it has the whole screen.
func (v *window) bodyOf(p *program) (in image.Rectangle) {
	if at := v.s.spot(p.run); v.s.whole && p == v.s.eye {
		in = v.pic.Rect
	} else if at != nil {
		in = v.body(at.At)
	}
	return in
}
