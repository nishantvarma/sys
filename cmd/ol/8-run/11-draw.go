// draw sends the view the lens's tree of th, its word, and what the lens says
// of itself, unless they are what it sent last: its own write to cur wakes it
// too.
func (l *lensing) draw(th thing) {
	ln := lenses[l.lens]
	tr, word := l.tree(th)
	l.watcher.Follow(l.made.follows...)
	switch {
	case l.msg != "":
		word = l.msg
	case len(th.held) > 0 && ln.typed:
		word += ", as ed holds it unsaved"
	case len(th.held) > 0:
		word += ", of the file as saved"
	}
	state := []string{ln.name}
	if n := tallyOf(ln.name, tr); n != "" {
		state = append(state, n)
	}
	w, h := l.ui.Size()
	d := fmt.Sprintf("%p %s %s %q %q %d %d", tr, th.at, l.row, word,
		state, w, h)
	if d == l.drew {
		return
	}
	l.drew = d
	l.ui.Draw(tr, word, state)
}
