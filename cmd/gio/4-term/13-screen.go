// screen is a terminal's rows as strips, those gone off its top and then its
// screen, as studio read gives them.
func screen(t *vt.Term) []*strip {
	var rows []*strip
	_, n := t.Size()
	for y := -t.Kept(); y < n; y++ {
		rows = append(rows, row(t.Line(y), false, 0, 0))
	}
	return rows
}
