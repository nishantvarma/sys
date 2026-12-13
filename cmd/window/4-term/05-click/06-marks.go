// marks is the text of the cells mark covers on terminal t (span), as st
// copies a selection: a line for each row, its trailing blanks dropped, but
// one line for the rows a line wraps on (wraps). A row gone from t since, as
// by a reset, is left out.
func marks(t *vt.Term, mark []image.Point) string {
	if len(mark) < 2 {
		return ""
	}
	cols, rows := t.Size()
	lo := max(min(mark[0].Y, mark[1].Y), -t.Kept())
	hi := min(max(mark[0].Y, mark[1].Y), rows-1)
	var lines []string
	var line []rune
	for y := lo; y <= hi; y++ {
		from, to := span(mark, y, cols)
		row := t.Line(y)
		for x, c := range row {
			if from <= x && x < to && c.Attr&vt.Wdummy == 0 {
				line = append(line, glyph(c))
			}
		}
		if y == hi || !wraps(row) {
			lines = append(lines,
				strings.TrimRight(string(line), " "))
			line = nil
		}
	}
	return strings.Join(lines, NL)
}
