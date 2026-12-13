// line draws a straight line between two cells.
func (p *page) line(a, b [2]int) {
	if a[0] > b[0] || a[1] > b[1] {
		a, b = b, a
	}
	for a != b {
		if a[0] < b[0] {
			p.lines[a] |= east
			a[0]++
			p.lines[a] |= west
		} else {
			p.lines[a] |= south
			a[1]++
			p.lines[a] |= north
		}
	}
}
