// printed puts out, which came on p's pty, on its screen. What a console gets
// while its program acts on a key, not drawn or asked since, is what the key
// ran: the console comes to the front until the program draws again (lower).
// What it gets at rest waits behind. A mark goes up with its text (vt.Gone).
func (s *host) printed(p *program, out []byte) {
	t := p.term
	if p.cons != nil {
		t = p.cons
		if p.acting {
			p.term = t
		}
	}
	was := t.Gone()
	t.Write(out)
	for i := range p.mark {
		p.mark[i].Y -= t.Gone() - was
	}
	if t.Rang() {
		s.rang = true
		p.rings = s.manages && p != s.eye
	}
	for _, said := range t.Told() {
		p.told(said, p == s.eye)
	}
}
