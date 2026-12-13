// run draws the lens and takes its keys until q quits it, outside a frame, or
// its view is gone. A key that names a node is a move to it (reach); every
// other key, or verb, is done by the first of the lens's bindings that is it,
// a right click coming as enter with the word it fell on. A wake comes as a
// resize, from the state folder or from what the lens follows (wt). An untyped
// lens reads git again at one only where what it follows is newer than its
// tree (stale), so that a wake from the state folder alone, every window's
// cur, costs no more than a move does.
func (l *lensing) run(ui outline.View, t *tty.Term,
	wt *watch.Watcher) error {
	var keys chan outline.Key
	if t != nil {
		go func() {
			for range wt.On {
				t.Wake()
			}
		}()
	} else {
		keys = make(chan outline.Key)
		go func() {
			for ev, ok := ui.Key(); ok; ev, ok = ui.Key() {
				keys <- ev
			}
			close(keys)
		}()
	}
	l.ui, l.t = taking{ui, keys, wt}, t
	moved := false // the last key was a move, which remakes nothing (tree)
	for !l.done {
		if c := state.Read(l.curf); l.follows && c != "" &&
			c != l.said {
			l.said, l.at, l.row = c, c, ""
		}
		if l.at == "" {
			l.at, _ = os.Getwd()
		}
		ln := lenses[l.lens]
		th := l.see(l.at)
		tr, word := l.tree(th, moved)
		wt.Follow(l.made.follows...)
		switch {
		case th.held && ln.typed:
			word += ", as ed holds it unsaved"
		case th.held:
			word += ", of the file as saved"
		}
		if l.msg != "" {
			word = l.msg
		}
		shows := []string{ln.name}
		if n := tallyOf(ln.name, tr); n != "" {
			shows = append(shows, n)
		}
		// its own write to cur wakes it too, so a draw the same as the
		// last is skipped
		w, h := ui.Size()
		d := fmt.Sprintf("%p %s %s %q %q %d %d", tr, th.at, l.row,
			word, shows, w, h)
		if d != l.drew {
			ui.Draw(tr, word, shows)
			l.drew = d
		}
		ev, ok := l.ui.Key()
		if !ok {
			return nil
		}
		moved = ev.Node != "" && ev.Verb == ""
		if ev.Node != "" && !l.reach(ev, th) {
			l.msg = "gone: " + ev.Node
			continue
		}
		if ev.Name == tty.KFocus || ev.Name == tty.KBlur {
			l.on, moved = ev.Name == tty.KFocus, true
			continue
		}
		if ev.Name == tty.KResize {
			moved = !ln.typed && !stale(l.made.follows, l.made.at)
			continue
		}
		l.msg = ""
		if ev.Verb != "" {
			l.msg = "no verb " + ev.Verb
		}
		for _, b := range l.bindings() {
			if ev.Verb == "" && b.key == ev.Name ||
				ev.Verb != "" && b.verb == ev.Verb {
				l.msg = b.act(l, ev)
				l.drew = "" // it may have shown help, or asked
				break
			}
		}
	}
	return nil
}
