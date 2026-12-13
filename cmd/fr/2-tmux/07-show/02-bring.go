// bring puts a tab in its slot's place, and leaves the eye where it is. The
// pane there goes out of sight, and the tab keeps it as @before, for Tab to
// show again (tabs.Turn's last). With no tab shown, the slot is the hidden
// panel, and unhide shows it. A zoomed pane's zoom goes to the tab (-Z), as in
// gio's window.
func (t *tmux) bring(win, slot string, tp tabPane, from string) error {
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
	return t.bars(win, slot)
}
