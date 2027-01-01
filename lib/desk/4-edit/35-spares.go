// spares does what puts tabs away or has them back, and where the tab with the
// eye shows no more by that, or is full no more, each is as it was. So what
// comes or goes by itself takes nobody's eye.
func (d *Desk) spares(do func()) {
	shows := func() bool {
		s := d.tree()
		if len(d.Eyed) == 0 || d.inside(s, d.Room) != nil {
			return true
		}
		return s.of(d.Eyed[0].Path()) == nil ||
			slices.ContainsFunc(s.Shown(), func(k *Spot) bool {
				return k.Run.Path() == d.Eyed[0].Path()
			})
	}
	was, by, showed := map[*Line]string{}, maps.Clone(d.By), shows()
	for _, l := range d.all {
		was[l] = l.Mark
	}
	full := func(l *Line) bool { return was[l] == "+" && l.Mark != "+" }
	if do(); showed && (!shows() || slices.ContainsFunc(d.all, full)) {
		for l, mark := range was {
			l.Mark = mark
		}
		d.By = by
	}
}
