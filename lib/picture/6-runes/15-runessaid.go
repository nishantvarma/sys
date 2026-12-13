// runesSaid writes what m carries where the page says it (span):
// beside a line going down, a cell clear of it, or over or under one
// going across.
func (m *arrow) runesSaid(g cells) {
	if x0, n := m.span(); n > 0 {
		g.write(x0, int(m.said[1]), m.label)
	}
}
