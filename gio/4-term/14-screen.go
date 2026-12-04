// screen is a terminal's rows as strips: those gone off its top (hist),
// then its screen, as the window draws them live and studio read gives
// them
func screen(t *vt.Term) []*strip {
	var rows []*strip
	_, n := t.Size()
	for y := -t.Kept(); y < n; y++ {
		rows = append(rows, row(t.Line(y), false))
	}
	return rows
}
