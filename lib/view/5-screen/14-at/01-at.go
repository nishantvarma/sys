// At is the node a cell of the view shows (spotAt): a row, or, on the top
// line, a place; "" where none. A click names what it falls on.
func (v *Term) At(x, y int) string { return v.spotAt(x, y).id }
