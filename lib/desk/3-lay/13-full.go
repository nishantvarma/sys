// full is the first in a group that has the mark +, which has the place of
// all, or nil. A Flat desk has none.
func (d *Desk) full(s *Spot) *Spot {
	for _, k := range s.Kids {
		if k.Line.Mark == "+" && k.Line != s.Line &&
			(s.In != nil || !d.Flat) {
			return k
		}
	}
	return nil
}
