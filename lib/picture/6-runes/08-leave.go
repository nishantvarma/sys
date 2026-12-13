// leave marks where a line leaves a box: a junction in its border, one
// way or the other, kept when a second line leaves by the same cell; or
// the line itself where no border is, as a band's.
func (g cells) leave(x, y int, fwd, back, line rune, forward bool) {
	if y < 0 || y >= len(g) || x < 0 || x >= len(g[y]) {
		return
	}
	switch g[y][x] {
	case '─', '│', fwd, back:
		g[y][x] = pick(forward, fwd, back)
	default:
		g[y][x] = line
	}
}
