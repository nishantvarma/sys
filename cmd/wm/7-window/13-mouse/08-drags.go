// drags is whether a move, left held, is a drag, and comes to another cell,
// at: so what it does there is done once. After a double click it is none, but
// a hand that is not still.
func (v *window) drags(at image.Point) bool {
	stays := at == v.from
	v.from = at
	if v.selects == "" && !stays {
		v.selects = tty.KDrag
	}
	return v.selects == tty.KDrag && !stays
}
