// names are those that a group has: the ones under it, and then those of its
// kinds, but for one that it has itself.
func (d *Desk) names(l *Line) []*Line {
	out := l.List()
	for _, k := range d.kinds(l) {
		for _, n := range k.List() {
			if named(out, n.Name) == nil {
				out = append(out, n)
			}
		}
	}
	return out
}
