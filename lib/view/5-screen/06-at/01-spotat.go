// spotAt is the spot a cell of the view is in, column x and row y from the
// view's top left, as drawn last; the zero spot where none is.
func (v *Term) spotAt(x, y int) spot {
	at := spot{}
	if y < 0 || y >= len(v.drew) {
		return at
	}
	for _, s := range v.drew[y].spots {
		if s.x <= x {
			at = s
		}
	}
	return at
}
