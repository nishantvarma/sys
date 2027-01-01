// lower puts a view's console behind it again, when the view draws. Its size
// is sent again as it is drawn, for the console took the changes of its place
// meanwhile (fit), and it, not its console, is told of the eye (eye).
func (s *host) lower(p *program) {
	p.term, p.cols, p.high = nil, 0, 0
	p.eye(s.eye == p)
}
