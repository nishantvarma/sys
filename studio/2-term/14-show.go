// show brings a tab of a slot into the slot's place in the frame's window
// (place): the pane there trades places with the tab's, which parks it
// out of sight (park), the tab keeping it, @before, for Tab to show again
// (tabs.Turn's last); the eye goes to the tab, so that keys reach it;
// one the window shows already stays where it is; and with none
// shown, the slot is the panel, hidden, and the tab shows it again, those
// hidden with it too (unhide). Then the slot's bars light theirs (bars).
func (t *tmux) show(win, slot string, tp tabPane, from string) error {
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	at := place(tps, win, from)
	switch {
	case at < 0:
		err = t.unhide(win, slot, tp.pane, tps)
	case !shows(tps, win, tp.pane):
		_, err = t.run("swap-pane", "-d", "-s", tp.pane, "-t",
			tps[at].pane)
		if err == nil {
			_, err = t.run("set", "-p", "-t", tp.pane, "@before",
				tps[at].pane)
		}
	}
	if err != nil {
		return err
	}
	if err := t.bars(win, slot); err != nil {
		return err
	}
	_, err = t.run("select-pane", "-t", tp.pane)
	return err
}
