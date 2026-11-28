// tree is what the lens shows of the thing, as nodes for a view to draw,
// and how it saw it: the thing, the tree the lens makes of it, its parts
// under it, the cursor on the row a move put it on, else the part at
// cur's line (mark). A move makes nothing: the tree drawn is marked
// again. Else a typed lens makes its tree once for each text it reads
// (made), and the diff, which reads git, makes it again, the tree drawn
// staying while what it makes is the same (same), so that a draw of it
// sends nothing new. A lens with nothing to show says why, dim, in a
// thing of no kind.
func (l *lensing) tree(th thing, moved bool) (*outline.Node, string) {
	m, ln := l.made, lenses[l.lens]
	kept := m.tree != nil && m.lens == l.lens && m.path == th.path &&
		m.note == th.note
	if !kept || !moved && (!ln.typed || th.note == "" ||
		!bytes.Equal(m.text, th.text)) {
		root, word, err := ln.makes(th)
		if err != nil {
			why := &outline.Node{ID: ln.name + "#1", Kind: "waits",
				Text: err.Error()}
			root = &outline.Node{Kids: []*outline.Node{why}}
		}
		root.ID, root.Text = th.path, th.path
		if kept && same(root, m.tree) {
			root = m.tree
		}
		m = made{l.lens, th.path, th.note, th.text, root, word}
		l.made = m
	}
	mark(m.tree, th.at, l.row)
	return m.tree, m.word
}
