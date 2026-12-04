// join brings a tab of a slot into the frame's window with the one in
// the slot's place, after it, the eye on it, as l join asks: beside it,
// or under it (way); half that one's room is its own. A panel hidden
// shows what it hid first; and one there already, or a place whose tab
// ended, is show's.
func (t *tmux) join(win, slot string, tp tabPane, from string) error {
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	at := place(tps, win, from)
	switch {
	case at < 0 && len(tps) > 0 && !shows(tps, win, tp.pane):
		hid := t.hidden(win, tps)
		if err := t.show(win, slot, hid, from); err != nil {
			return err
		}
		if hid.pane == tp.pane {
			return nil
		}
		return t.join(win, slot, tp, hid.pane)
	case at < 0 || tps[at].dead || shows(tps, win, tp.pane):
		return t.show(win, slot, tp, from)
	}
	if _, err := t.run("join-pane", "-d", t.way(win, slot), "-s",
		tp.pane, "-t", tps[at].pane); err != nil {
		return err
	}
	if err := t.bars(win, slot); err != nil {
		return err
	}
	_, err = t.run("select-pane", "-t", tp.pane)
	return err
}
