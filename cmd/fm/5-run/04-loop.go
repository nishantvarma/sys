// loop follows cur, draws, takes a key and does it (press), until a quit or
// the view is gone. It reads the folder again only when it may have changed
// (watch), so a move reads nothing. Keys that come together, a wheel's turn or
// a held j, are said and drawn once, after the last of them is read.
func (m *fm) loop() {
	m.watch()
	for !m.done {
		m.follow()
		m.keep()
		m.heed()
		if m.watcher == nil || m.stale.Load() {
			m.ls()
			m.keep() // less what is gone
		}
		if m.t == nil || !m.t.Pending() {
			m.say()
			m.draw()
		}
		ev, ok := m.ui.Key()
		if !ok {
			return
		}
		if ev.Name == tty.KResize { // or a wake: no key
			continue
		}
		switch {
		case ev.Name == tty.KFocus || ev.Name == tty.KBlur:
			// the eye coming back says the row again, for another
			// pane may have said its own meanwhile
			m.on, m.said = ev.Name == tty.KFocus, ""
		case ev.Node != "" && !m.reach(ev.Node):
			m.flash("gone: " + ev.Node)
		case ev.Name == tty.KDrag:
			m.msg = ""
			m.drag()
		default:
			m.press(ev)
		}
	}
}
