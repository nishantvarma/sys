// wordat is the word at cell at of terminal t, its first cell and its last, as
// tmux takes the word under a click (`tmux/conf:/word-separators/`), and none
// on a blank. at.Y is a line as vt.Line counts it.
func wordat(t *vt.Term, at image.Point) []image.Point {
	line := t.Line(at.Y)
	blank := func(x int) bool {
		return glyph(line[x]) == ' ' && line[x].Attr&vt.Wdummy == 0
	}
	if blank(at.X) {
		return nil
	}
	a, z := at, at
	for a.X > 0 && !blank(a.X-1) {
		a.X--
	}
	for z.X+1 < len(line) && !blank(z.X+1) {
		z.X++
	}
	return []image.Point{a, z}
}
