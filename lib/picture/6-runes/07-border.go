// border draws a box's border, round, in its outer cells.
func (g cells) border(x, y, w, h int) {
	if w < 2 || h < 2 {
		return
	}
	for i := x + 1; i < x+w-1; i++ {
		g.put(i, y, '─')
		g.put(i, y+h-1, '─')
	}
	for j := y + 1; j < y+h-1; j++ {
		g.put(x, j, '│')
		g.put(x+w-1, j, '│')
	}
	g.put(x, y, '╭')
	g.put(x+w-1, y, '╮')
	g.put(x, y+h-1, '╰')
	g.put(x+w-1, y+h-1, '╯')
}
