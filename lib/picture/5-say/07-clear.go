// clear is whether m's word, where it is said now, stands on no cell t
// has taken; a cell past the picture's side is room that fit makes, and a
// row past its top or bottom is no room.
func (m *arrow) clear(t [][]bool) bool {
	x0, n := m.span()
	y := int(math.Floor(m.said[1]))
	if y < 0 || y >= len(t) {
		return false
	}
	for x := x0; x < x0+n; x++ {
		if x >= 0 && x < len(t[y]) && t[y][x] {
			return false
		}
	}
	return true
}
