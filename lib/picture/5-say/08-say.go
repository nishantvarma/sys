// say puts what each message says where it stands clear of every box,
// line and word put before it, as near its line's middle as there is room
// (places); a word with no room anywhere stays where route put it.
func (f *Picture) say() {
	t := f.taken()
	for _, m := range f.arrows {
		if runes(m.label) == 0 {
			continue
		}
		ps := m.places()
		m.said, m.anchor = ps[0].at, ps[0].anchor
		for _, p := range ps {
			m.said, m.anchor = p.at, p.anchor
			if m.clear(t) {
				break
			}
			m.said, m.anchor = ps[0].at, ps[0].anchor
		}
		x0, n := m.span()
		if y := int(math.Floor(m.said[1])); y >= 0 && y < len(t) {
			for x := max(0, x0); x < x0+n && x < len(t[y]); x++ {
				t[y][x] = true
			}
		}
	}
}
