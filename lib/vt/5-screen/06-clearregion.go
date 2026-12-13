// clearregion blanks the cells of the rectangle from x1, y1 to x2, y2,
// in the cursor's colours, st's tclearregion.
func (t *Term) clearregion(x1, y1, x2, y2 int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	x1, x2 = limit(x1, 0, t.cols-1), limit(x2, 0, t.cols-1)
	y1, y2 = limit(y1, 0, t.rows-1), limit(y2, 0, t.rows-1)
	c := Cell{Rune: ' ', Fg: t.c.attr.Fg, Bg: t.c.attr.Bg}
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			t.lines[y][x] = c
		}
	}
}
