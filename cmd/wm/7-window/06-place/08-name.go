// name is the path of the name at a point, on a tag, or "". The blank at
// either side of it is its own.
func (v *window) name(at image.Point) string {
	on, _ := v.under(v.s.screen, at)
	x := at.X/v.text.cell - on.At.X
	for _, w := range v.tag(on) {
		if at.In(v.band(on)) && x >= w.X-1 &&
			x <= w.X+tty.Width(w.Text) {
			return w.Run.Path()
		}
	}
	return ""
}
