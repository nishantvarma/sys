// slide takes terminal p's view to where the pointer is along its edge (slid),
// and the eye to p, as any press there does.
func (v *window) slide(p *program) {
	v.s.front(p)
	in := v.bodyOf(p)
	back := slid(p.term.Kept(), p.high, v.at.Y-in.Min.Y, in.Dy())
	p.term.Scroll(back - p.term.Back())
}
