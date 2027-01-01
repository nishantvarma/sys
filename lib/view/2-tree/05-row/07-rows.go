// rows are what the view lays out: the kids of the tree drawn last or, of an
// outline, the rows each part shows under it (under). None before the first
// draw.
func (v *Term) rows() []*tree.Node {
	switch {
	case v.last == nil:
		return nil
	case !v.isOutline():
		return v.last.Kids
	}
	var out []*tree.Node
	var walk func(ns []*tree.Node)
	walk = func(ns []*tree.Node) {
		for _, n := range ns {
			out = append(out, n)
			walk(v.under(n))
		}
	}
	walk(v.under(v.last))
	return out
}
