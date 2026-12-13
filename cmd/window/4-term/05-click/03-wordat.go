// wordAt is the word at cell at of terminal t, its first cell and its last, as
// tmux takes the word under a click (`tmux/conf:/word-separators/`): what
// stands between blanks on its line (lineAt), and none on a blank.
func wordAt(t *vt.Term, at image.Point) []image.Point {
	ends, line := lineAt(t, at), []vt.Cell{}
	top := ends[0].Y
	for y := top; y <= ends[1].Y; y++ {
		line = append(line, t.Line(y)...)
	}
	blank := func(i int) bool {
		return glyph(line[i]) == ' ' && line[i].Attr&vt.Wdummy == 0
	}
	cols, _ := t.Size()
	a := (at.Y-top)*cols + at.X
	if blank(a) {
		return nil
	}
	z := a
	for a > 0 && !blank(a-1) {
		a--
	}
	for z+1 < len(line) && !blank(z+1) {
		z++
	}
	return []image.Point{image.Pt(a%cols, top+a/cols),
		image.Pt(z%cols, top+z/cols)}
}
