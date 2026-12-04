// sources is what a folder's render was read from, set as the text under
// it (docPage): each file and folder its parts name, once, in the order
// the render has them, its README first, a path from dir a line, as find
// lists the folder.
func sources(root *outline.Node, dir string) string {
	var out []string
	seen := map[string]bool{}
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, n := range ns {
			p, _ := outline.Address(n.ID)
			r, err := filepath.Rel(dir, p)
			if outline.Placed(n.ID) && err == nil && !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
			walk(n.Kids)
		}
	}
	walk(root.Kids)
	return strings.Join(out, "\n")
}
