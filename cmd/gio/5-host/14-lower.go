// lower puts a program's console behind its view again, when the program
// draws. Its size is sent again as it is drawn, for the console took the
// slot's changes meanwhile (pane), and it is told whether it has the eye,
// which its console was told instead (eye).
func (s *studio) lower(p *pane) {
	p.term, p.cols, p.high = nil, 0, 0
	if !s.lone() {
		p.eye(s.order[s.eye] == p)
	}
}
