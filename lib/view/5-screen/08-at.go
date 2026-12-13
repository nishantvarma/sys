// At is the node a cell of the view shows, column x and row y from the view's
// top left, as drawn last: a row, a picture's part or message, or, on the top
// line, a place; "" where none. A click names what it falls on.
func (v *Term) At(x, y int) string {
	at := ""
	if y < 0 || y >= len(v.drew) {
		return at
	}
	for _, s := range v.drew[y].spots {
		if s.x <= x {
			at = s.id
		}
	}
	return at
}
