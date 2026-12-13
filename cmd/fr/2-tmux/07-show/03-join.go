// join brings a tab in beside the one in its slot's place, or under it
// (way), taking half its room, and the eye stays where it is. A hidden panel
// first shows what it hid. Where the place's tab ended, the tab takes it.
func (t *tmux) join(win, slot string, tp tabPane, from string) error {
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	at := place(tps, win, from)
	switch {
	case at < 0 && len(tps) > 0 && !shows(tps, win, tp.pane):
		hid := t.hidden(win, tps)
		if err := t.bring(win, slot, hid, from); err != nil {
			return err
		}
		if hid.pane == tp.pane {
			return nil
		}
		return t.join(win, slot, tp, hid.pane)
	case at < 0 || tps[at].dead || shows(tps, win, tp.pane):
		return t.bring(win, slot, tp, from)
	}
	if _, err := t.run("join-pane", "-d", t.way(win, slot), "-s",
		tp.pane, "-t", tps[at].pane); err != nil {
		return err
	}
	return t.bars(win, slot)
}
