// Lay is all that a desk has, as it shows in a room of w by h letters. The
// last row is the desk's own tag, and its groups stand in what is left, two
// letters from the sides, and a row from the tag and from the top. A Flat desk
// has neither.
func (d *Desk) Lay(w, h int) (*Spot, error) {
	s := d.tree()
	d.Room = Place{0, 0, w, h}
	if !d.Flat {
		s.At, d.Room = Place{0, h - 1, w, 1}, Place{2, 1, w - 4, h - 3}
	}
	return s, d.inside(s, d.Room)
}
