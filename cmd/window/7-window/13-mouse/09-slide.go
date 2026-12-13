// slide takes terminal p's view to where the pointer is along its edge (slid),
// and the eye to p, as any press there does.
func (v *window) slide(p *pane) {
	v.s.focusOn(p)
	for _, h := range v.hits {
		if h.p == p {
			back := slid(p.term.Kept(), p.high,
				v.at.Y-h.area.Min.Y, h.area.Dy())
			p.term.Scroll(back - p.term.Back())
		}
	}
}
