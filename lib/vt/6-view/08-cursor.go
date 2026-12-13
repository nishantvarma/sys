// Cursor is the cell the cursor is drawn on: a wide rune's own, when it
// stands on the cell the rune covers, as st's draw moves it, but never
// off the line, where a DCH can leave a covered cell (setchar).
func (t *Term) Cursor() (x, y int) {
	x, y = t.c.x, t.c.y
	if t.lines[y][x].Attr&Wdummy != 0 && x > 0 {
		x--
	}
	return x, y
}
