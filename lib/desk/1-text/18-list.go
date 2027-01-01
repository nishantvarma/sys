// List is the names under a line, those that name a shape left out: the
// tabs of a group, and the groups of the desk.
func (l *Line) List() (out []*Line) {
	for _, k := range l.Kids {
		if k.Name != "" && !k.isShape() {
			out = append(out, k)
		}
	}
	return out
}
