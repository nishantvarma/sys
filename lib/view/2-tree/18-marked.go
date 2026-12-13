func (v *Term) marked() *outline.Node {
	var find func(ns []*outline.Node) *outline.Node
	find = func(ns []*outline.Node) *outline.Node {
		for _, n := range ns {
			if n.Cur {
				return n
			}
			if c := find(n.Kids); c != nil {
				return c
			}
		}
		return nil
	}
	return find(v.last.Kids)
}
