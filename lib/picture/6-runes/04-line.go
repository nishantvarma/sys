// line puts a message's rune at x, y where the cell is blank, and ┼ where
// it crosses another's line; it leaves a box's border and words as they
// are, so a line that must cross a box passes behind it.
func (g cells) line(x, y int, r rune) {
	if y < 0 || y >= len(g) || x < 0 || x >= len(g[y]) {
		return
	}
	switch c := g[y][x]; {
	case c == ' ':
		g[y][x] = r
	case c == '│' && r == '─', c == '─' && r == '│':
		g[y][x] = '┼'
	}
}
