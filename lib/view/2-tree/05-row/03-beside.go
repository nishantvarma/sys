// beside is whether n, under part p, stands on p's row with none of its own: a
// lead, a table's cell and, in an outline, what p does not show.
func (v *Term) beside(n, p *outline.Node) bool {
	switch {
	case n.Kind == "cell":
		return true
	case !v.isOutline():
		return n == lead(p)
	}
	return !slices.Contains(v.holding(p), n)
}
