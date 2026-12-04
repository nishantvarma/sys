// lower puts a program's console behind its view again, as the program
// draws once what it ran is done: its size is said again as it is drawn,
// for the console took the slot's changes meanwhile (pane), and it hears
// whether it has the eye, which its console heard instead (eye)
func (s *studio) lower(p *pane) {
	p.term, p.cols, p.high = nil, 0, 0
	if !s.lone() {
		p.eye(s.order[s.eye] == p)
	}
}
