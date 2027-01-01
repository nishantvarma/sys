// Tag is the row of names of a group: what it is called, which is its name,
// but for the size that the window says while the hand sizes it; then the
// names that it has, and at the right end the signs, which are all that the
// kind * has, or on the desk the kind desk. Where they do not all fit the last
// of the names goes first, then the end of what it is called, then a sign. On
// the desk a sign that it has a group of is a blank, for that stands at the
// left, or else on the screen; the others keep their place.
func (d *Desk) Tag(s *Spot, called string) (out []Word) {
	kind, right := "*", s.At.W
	if s.In == nil {
		kind = "desk"
	}
	var names, signs []*Spot
	for _, l := range cmp.Or(named(d.shared.Kids, kind), &Line{}).List() {
		signs = append(signs, &Spot{Line: l,
			Run: d.run(s.Run.Path(), s.Line, l)})
		right -= tty.Width(l.Name) + 2
	}
	itself := &Spot{Line: s.Line, Run: s.Run} // where it is no tab
	for _, k := range s.Kids {
		i := slices.IndexFunc(signs, func(o *Spot) bool {
			return o.Line == k.Line
		})
		switch {
		case k.Line == s.Line:
			itself = k
		case i >= 0:
			signs[i] = k
		default:
			names = append(names, k)
		}
	}
	right = max(0, right)
	own, from := []rune(called), 0
	for len(own) > 0 && tty.Width(string(own))+2 > right {
		own = own[:len(own)-1]
	}
	if len(own) > 0 {
		from = tty.Width(string(own)) + 2
		out = append(out, Word{itself, string(own), 1})
	}
	out = append(out, row(names, from, right)...)
	return append(out, slices.DeleteFunc(row(signs, right, s.At.W),
		func(w Word) bool {
			g := s.For(w.Run)
			return s.In == nil && w.In == nil && (g.Shows() ||
				slices.ContainsFunc(out, func(o Word) bool {
					return o.Spot == g
				}))
		})...)
}
