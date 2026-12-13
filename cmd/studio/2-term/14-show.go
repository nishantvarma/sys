// show brings a tab into its slot's place. The pane there goes out of
// sight, and the tab keeps it as @before, for Tab to show again
// (tabs.Turn's last). With no tab shown, the slot is the hidden panel, and
// unhide shows it. A zoomed pane's zoom goes with the eye to the tab (-Z), as
// in gio's window.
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
		_, err = t.run("swap-pane", "-d", "-Z", "-s", tp.pane, "-t",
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
	_, err = t.run("select-pane", "-Z", "-t", tp.pane)
	return err
}
