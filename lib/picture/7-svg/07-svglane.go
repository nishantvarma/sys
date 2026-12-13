// svgLane draws l: its label in the column at left, level with the first
// line in it, with its note under the label when it holds boxes; then the
// band itself.
func (f *Picture) svgLane(s *strings.Builder, l *box) {
	row := float64(l.y) + 1.5
	if len(l.kids) > 0 {
		row++
	}
	text(s, 0, row, "start", "lane", l.label)
	if len(l.kids) > 0 {
		for i, t := range l.lines {
			text(s, 0, row+1+float64(i), "start", "note", t)
		}
	}
	l.svg(s, 0)
}
