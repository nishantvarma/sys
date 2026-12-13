// drags is whether a move to cell at, left held, is a drag: it has left the
// cell pressed. After a double click it is none, but a hand that is not still.
func (v *window) drags(at image.Point) bool {
	if v.selects == "" && at != v.from {
		v.selects = tty.KDrag
	}
	return v.selects == tty.KDrag
}
