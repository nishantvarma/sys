// holds is whether a line is l, or stands under it at any depth.
func (l *Line) holds(o *Line) bool {
	return o == l || slices.ContainsFunc(l.Kids,
		func(k *Line) bool { return k.holds(o) })
}
