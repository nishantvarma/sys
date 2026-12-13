// show puts tab p in its slot, alone, and the eye stays where it is. One in
// sight stays as it stands, and a hidden panel shows again when p is in it.
func (s *fr) show(p *pane) {
	if p.name == s.panel {
		s.hidden = false
	}
	if !slices.Contains(s.order, p) {
		s.only(p)
	}
}
