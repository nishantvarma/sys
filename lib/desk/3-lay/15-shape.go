// shape reads the shape that a line says, _ where it says none. A word that is
// no name of the group may be called a shape, which stands there, but not in
// itself, in.
func (d *Desk) shape(by *Line, s *Spot, in ...string) (*Part, error) {
	p, err := readShape(cmp.Or(by.Shape, "_"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", by.said, err)
	}
	for _, w := range p.words() {
		l := d.called(w.Word)
		if l == nil || s.kid(w.Word) != nil ||
			slices.Contains(in, w.Word) {
			continue
		}
		q, err := d.shape(l, s, append(in, w.Word)...)
		if err != nil || w == p {
			return q, err
		}
		w.Word, w.Op, w.Kids = "", "|", []*Part{q}
	}
	return p, nil
}
