// folders are the folders the lens follows (watch) for a change to th: a
// file's folder, or a folder and every folder its tree holds.
func folders(th thing, t *tree.Node) []string {
	if !th.dir {
		return []string{filepath.Dir(th.path)}
	}
	out := []string{th.path}
	every(t.Kids, func(n *tree.Node) {
		if n.Kind == "folder" {
			out = append(out, n.ID)
		}
	})
	return out
}
