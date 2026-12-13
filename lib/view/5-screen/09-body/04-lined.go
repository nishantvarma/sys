// lined is row n as its lines, w wide: a leaf shown whole as set (leaf), lit
// if it is the cursor's or selected; any other row as paint draws it.
func (v *Term) lined(n *outline.Node, w, at int,
	here *outline.Node) []line {
	if !v.inWhole(n) {
		var out []line
		for _, k := range v.paint(n, w, at, here) {
			out = append(out, line{ink: k,
				spots: []spot{{x: 0, id: n.ID}}})
		}
		return out
	}
	ls := v.leaf(n, w)
	if n != here && !n.Sel {
		return ls
	}
	out := make([]line, len(ls))
	for j, l := range ls {
		out[j] = lit(l, n == here)
	}
	return out
}
