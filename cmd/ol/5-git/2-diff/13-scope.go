// scope lights what the diff's acts would take on the row named id, as part
// reads it, with Sel, and all it holds, as fm's selected files are, and
// returns that part; nil, nothing lit, where they take none (refused), as on
// a commit, but the one u undoes (newest).
func scope(t *tree.Node, id string) *tree.Node {
	way, _, _ := part(t, id)
	if refused(way) != nil && !newest(way) {
		return nil
	}
	lit := way[len(way)-1:]
	every(lit, func(n *tree.Node) { n.Sel = true })
	return lit[0]
}
