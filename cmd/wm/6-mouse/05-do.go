// do is a middle press at cell x, y of p: it puts a text's word or selection,
// or what a view names there, in a terminal (plumb).
func (s *host) do(p *program, x, y int) {
	text := ""
	if p.isText() {
		text = p.clicked(x, y)
	} else if y > 0 {
		text = p.v.Named(x, y)
	}
	s.plumb(text, s.dir, "-a")
}
