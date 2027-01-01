// tree is the tree the lens shows of th, with the cursor marked and what the
// lens's acts would take there lit (mark), and its word. A move only marks it
// again, but where the light moves with it, or where you were does (was), the
// tree gets a new root, for a host down a pipe, told only the cursor of a tree
// drawn again, takes it whole
// (`lib/tree/1-node/03-view.go:/changes nothing in it but its cursor/`).
// Otherwise a typed lens makes its tree once for each text (made), and a
// folder's again only when something in it is newer (stale), not at every
// wake; the diff reads git each time. A tree that says the same as the last
// (same) is kept as the last, so a draw of it sends nothing new.
func (l *lensing) tree(th thing) (*tree.Node, string) {
	m, ln, was := l.made, lenses[l.lens], l.was()
	kept := m.tree != nil && m.lens == l.lens && m.of.path == th.path &&
		m.of.note == th.note && m.of.commit == th.commit
	if !kept || !l.still && (!ln.typed ||
		th.dir && stale(m.follows, m.at) ||
		!th.dir && th.note == "" ||
		!bytes.Equal(m.of.text, th.text) ||
		!maps.EqualFunc(m.of.held, th.held, bytes.Equal)) {
		at := time.Now()
		root, word, follows := ln.rooted(th)
		root.Tags = was
		if kept && same(root, m.tree) {
			root = m.tree
		}
		if kept && l.acted != "" {
			l.row = took(m.tree, root, l.acted)
		}
		l.acted = ""
		m = made{l.lens, th, root, word, follows, at}
		l.made = m
	}
	if l.row == "" && th.commit != "" { // its row in hist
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
