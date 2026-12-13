// marks is the text of the cells mark covers on terminal t (span), a line
// each, its trailing blanks dropped, as st copies a selection. A line gone
// from t since, as by a reset, is left out.
func marks(t *vt.Term, mark []image.Point) string {
	if len(mark) < 2 {
		return ""
	}
	cols, rows := t.Size()
	lo := max(min(mark[0].Y, mark[1].Y), -t.Kept())
	hi := min(max(mark[0].Y, mark[1].Y), rows-1)
	var lines []string
	for y := lo; y <= hi; y++ {
		from, to := span(mark, y, cols)
		var line []rune
		for x, c := range t.Line(y) {
			if from <= x && x < to && c.Attr&vt.Wdummy == 0 {
				line = append(line, glyph(c))
			}
		}
		lines = append(lines, strings.TrimRight(string(line), " "))
	}
	return strings.Join(lines, "\n")
}
