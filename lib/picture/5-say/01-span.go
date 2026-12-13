// span is where m's word stands, in cells: its first column, and how
// many it takes; runesSaid writes it there, and the page's text falls
// inside it.
func (m *arrow) span() (x0, n int) {
	n = runes(m.label)
	switch m.anchor {
	case "end":
		return int(m.said[0]) - n, n
	case "start":
		return int(m.said[0]) + 1, n
	}
	return int(math.Round(m.said[0] - float64(n)/2)), n
}
