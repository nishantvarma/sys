// folders are the folders the lens follows (watch) for a change to th: a
// file's folder, or a folder and every folder its tree holds.
func folders(th thing, t *outline.Node) []string {
	if !th.dir {
		return []string{filepath.Dir(th.path)}
	}
	out := []string{th.path}
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, n := range ns {
			if n.Kind == "dir" {
				out = append(out, n.ID)
			}
			walk(n.Kids)
		}
	}
	walk(t.Kids)
	return out
}
