// tree is the tree the lens shows of th, with the cursor marked and what the
// lens's acts would take there lit (mark), and its word. A move only marks it
// again, but where the light moves with it, or where you were does (was), the
// tree gets a new root, for a host down a pipe, told only the cursor of a tree
// drawn again, takes it whole
// (`lib/outline/1-node/03-view.go:/changes nothing in it but its cursor/`).
// Otherwise a typed lens makes its tree once for each text (made), and a
// folder's again only when something in it is newer (stale), not at every
// wake; the diff reads git each time. A tree that says the same as the last
// (same) is kept as the last, so a draw of it sends nothing new.
func (l *lensing) tree(th thing, moved bool) (*outline.Node, string) {
	m, ln, was := l.made, lenses[l.lens], l.was()
	kept := m.tree != nil && m.lens == l.lens && m.path == th.path &&
		m.note == th.note && m.commit == th.commit
	if !kept || !moved && (!ln.typed || th.dir && stale(m.follows, m.at) ||
		!th.dir && th.note == "" || !bytes.Equal(m.text, th.text)) {
		at := time.Now()
		root, word, follows, err := ln.makes(th)
		if err != nil { // what it waits for comes in cur's folder too
			why := &outline.Node{ID: ln.name + "#1", Kind: "waits",
				Text: err.Error()}
			id := "" // where it waits, as a git lens's top
			if root != nil {
				id = root.ID
			}
			root = &outline.Node{ID: id, Text: th.path,
				Kids: []*outline.Node{why}}
			follows = append(folders(th, root), follows...)
		}
		if root.ID == "" {
			root.ID, root.Text = th.path, th.path
		}
		root.Tags = was
		if kept && same(root, m.tree) {
			root = m.tree
		}
		if kept && l.acted != "" {
			l.row = took(m.tree, root, l.acted)
		}
		l.acted = ""
		m = made{l.lens, th.path, th.note, th.commit, th.text, root,
			word, follows, at}
		l.made = m
	}
	if l.row == "" && th.commit != "" { // the history's row of it
		for _, k := range m.tree.Kids {
			if strings.HasPrefix(th.commit, k.ID) {
				l.row = k.ID
			}
		}
	}
	if mark(m.tree, l.here(), l.row, ln.scope) ||
		!slices.Equal(was, m.tree.Tags) {
		root := *m.tree
		root.Tags = was
		l.made.tree = &root
	}
	return l.made.tree, m.word
}
