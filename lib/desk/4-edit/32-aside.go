// aside is the place of a group that the hand puts on the desk: three letters
// and a row on from each that has its corner there already, and as much less,
// so that both are seen and it stands in the room.
func (d *Desk) aside(l *Line, p Place) *Place {
	for _, o := range d.List() {
		if o != l && o.At != nil && o.At.X == p.X && o.At.Y == p.Y {
			p = Place{p.X + 3, p.Y + 1, max(1, p.W-3),
				max(2, p.H-1)}
		}
	}
	return &p
}
