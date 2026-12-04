// folders are where a change to what the lens is on shows, the folders it
// follows (watch): a file's folder; a folder itself, and each folder its
// tree holds, read whole (listed), so that a save in any, anyone's, is
// heard.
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
