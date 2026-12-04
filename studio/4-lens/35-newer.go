// newer is whether anything a tree names, a folder or a file, is newer than
// at, as make asks of a target: stamped within grain of it, or gone.
func newer(t *outline.Node, at time.Time) bool {
	seen := map[string]bool{}
	var walk func(n *outline.Node) bool
	walk = func(n *outline.Node) bool {
		p, _ := outline.Address(n.ID)
		if !seen[p] {
			seen[p] = true
			fi, err := os.Stat(p)
			if err != nil || fi.ModTime().After(at.Add(-grain)) {
				return true
			}
		}
		return slices.ContainsFunc(n.Kids, walk)
	}
	return walk(t)
}
