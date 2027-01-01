// rooted is what the lens makes of th, always a tree. Where it has none, a row
// of kind waits says why, under the root it would have had, a git lens's top,
// and what it waits for may come in cur's folder too. A root that the lens did
// not name is the thing's path.
func (ln lens) rooted(th thing) (*tree.Node, string, []string) {
	root, word, follows, err := ln.makes(th)
	if err != nil {
		id := ""
		if root != nil {
			id = root.ID
		}
		root = &tree.Node{ID: id, Text: th.path,
			Kids: []*tree.Node{{ID: ln.name + "#1",
				Kind: "waits", Text: err.Error()}}}
		follows = append(folders(th, root), follows...)
	}
	if root.ID == "" {
		root.ID, root.Text = th.path, th.path
	}
	return root, word, follows
}
