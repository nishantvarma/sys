// focusOn gives the eye to pane p, when the frame shows it, a program
// still runs in it and it has the eye not already
func (s *studio) focusOn(p *pane) {
	i := slices.Index(s.order, p)
	if i >= 0 && i != s.eye && !p.gone && !s.away(p) {
		s.focus(i)
	}
}
