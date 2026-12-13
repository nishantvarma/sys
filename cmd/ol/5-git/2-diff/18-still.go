// still is whether git, read again, holds part n of a diff's tree of the
// repository at top as n has it: X takes only what it asked of, and a hunk is
// found by the line it starts at alone (patch), so a change saved since, to
// its lines or its file, would go with it unseen.
func still(top string, n *outline.Node) bool {
	now, _, _, err := diffed(thing{path: top})
	if err != nil {
		return false
	}
	way := trail(now.Kids, n.ID)
	return len(way) > 0 && same(way[len(way)-1], n)
}
