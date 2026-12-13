// turns gives each link that is not straight a row to turn in, from 0, and
// says how many rows there are. Two that pass share none, and one that arrives
// in the column another leaves by turns below it, or the two would be one
// line.
func turns(ls []*link) int {
	var left, done []*link
	for _, l := range ls {
		if from, to := l.ends(); from != to {
			left = append(left, l)
		}
	}
	rows := 0
	for len(left) > 0 {
		i := max(0, slices.IndexFunc(left, func(l *link) bool {
			return !slices.ContainsFunc(left, l.under)
		}))
		l := left[i]
		left = slices.Delete(left, i, i+1)
		for _, m := range done {
			if l.under(m) {
				l.turn = max(l.turn, m.turn+1)
			}
		}
		for slices.ContainsFunc(done, l.passes) {
			l.turn++
		}
		rows, done = max(rows, l.turn+1), append(done, l)
	}
	return rows
}
