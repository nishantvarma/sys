// keep puts a line leaving the main screen's top at hist's end, without
// the spaces at its end that have no colour of their own, in whatever
// foreground they were cleared. A view scrolled back moves back with it,
// so what is seen holds still.
func (t *Term) keep(line []Cell) {
	n := len(line)
	for n > 0 && line[n-1].Rune == ' ' && line[n-1].Bg == Back &&
		line[n-1].Attr == 0 {
		n--
	}
	t.hist = append(t.hist, slices.Clone(line[:n]))
	t.gone++
	if len(t.hist) > histrows {
		t.hist = slices.Delete(t.hist, 0, histdrop)
	}
	if t.back > 0 {
		t.back = min(t.back+1, len(t.hist))
	}
}
