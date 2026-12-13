// scope lights what the diff's acts would take on the row named id, as part
// reads it, with Sel, and all it holds, as fm's selected files are, and
// returns that part; nil, nothing lit, where they take none (refused), as on
// a commit unpushed.
func scope(t *outline.Node, id string) *outline.Node {
	way, _, _ := part(t, id)
	if refused(way) != nil {
		return nil
	}
	var light func(n *outline.Node)
	light = func(n *outline.Node) {
		n.Sel = true
		for _, k := range n.Kids {
			light(k)
		}
	}
	light(way[len(way)-1])
	return way[len(way)-1]
}
