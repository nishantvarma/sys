// loop draws the lens, takes a key and does it, until q quits it, outside a
// frame, or its view is gone. A key that names a node is a move to it (reach),
// unless the node stands above the tree (above); every other key, or verb, is
// an act of the lens's (bound), a right click coming as enter with the word it
// fell on. A wake comes as a resize. An untyped lens reads git again at one
// only where what it follows is newer than its tree (stale), so that a wake
// from the state folder alone, every window's cur, costs no more than a move
// does.
func (l *lensing) loop() error {
	if err := l.watch(); err != nil {
		return err
	}
	for !l.done {
		l.follow()
		th := l.see(l.at)
		l.draw(th)
		ev, ok := l.ui.Key()
		if !ok {
			break
		}
		l.still = ev.Node != "" && ev.Verb == ""
		if l.above(ev) {
			continue
		}
		if ev.Node != "" && !l.reach(ev, th) {
			l.msg = "gone: " + ev.Node
			continue
		}
		switch ev.Name {
		case tty.KFocus, tty.KBlur:
			l.on, l.still = ev.Name == tty.KFocus, true
			continue
		case tty.KResize:
			l.still = !lenses[l.lens].typed &&
				!stale(l.made.follows, l.made.at)
			continue
		}
		l.msg = ""
		switch b := l.bound(ev); {
		case b != nil:
			l.msg = b.act(l, ev)
			l.drew = "" // it may have shown help, or asked
		case ev.Verb != "":
			l.msg = "no verb " + ev.Verb
		}
	}
	return nil
}
