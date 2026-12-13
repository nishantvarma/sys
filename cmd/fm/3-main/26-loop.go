// loop draws, takes a key and acts on it, until a quit or the view is gone.
// It reads the folder again only when it may have changed (watch), so a
// move reads nothing. Keys that come together, a wheel's turn or a held j,
// are said and drawn once, after the last of them is read.
func (m *fm) loop() {
	m.watch()
	for !m.done {
		m.follow()
		if m.watcher == nil || m.stale.Load() {
			m.ls()
		}
		if m.t == nil || !m.t.Pending() {
			m.say()
			m.draw()
		}
		ev, ok := m.ui.Key()
		k := ev.Name
		if !ok {
			return
		}
		if k == tty.KResize {
			continue
		}
		m.keyed++
		if k == tty.KInt {
			k = "q"
		}
		if k == tty.KFocus || k == tty.KBlur {
			m.on = k == tty.KFocus
			// the eye coming back says the row again, for another
			// pane may have said its own meanwhile
			m.said = ""
			continue
		}
		// a key on a row puts the cursor there; one on a node gone
		// since it was drawn goes with it, for it was meant for that
		// node and not the cursor's
		if ev.Node != "" && !m.reach(ev.Node) {
			m.flash("gone: " + ev.Node)
			continue
		}
		m.msg = ""
		armed := m.armed // another key takes a warning back
		if b, hit := m.keys[k]; hit {
			m.stale.Store(true) // a verb may change the folder
			b.act()
		}
		if m.armed == armed {
			m.armed = ""
		}
	}
}
