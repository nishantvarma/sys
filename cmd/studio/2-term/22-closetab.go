// closeTab ends tps[at]. The next live tab takes its place first, as in
// died, unless live tabs are shown beside it. The tab leaves its slot and
// tab line before the kill, for the kill ends studio too when studio runs
// in that tab's own shell, as l close does.
func (t *tmux) closeTab(win, slot string, tps []tabPane, at int) error {
	shown := tps[at]
	if n, ok := next(tps, at); ok && !beside(tps, win, shown.pane) {
		if err := t.show(win, slot, n, shown.pane); err != nil {
			return err
		}
	}
	if _, err := t.run("set", "-pu", "-t", shown.pane,
		"@slot"); err != nil {
		return err
	}
	if err := t.bars(win, slot); err != nil {
		return err
	}
	_, err := t.run("kill-pane", "-t", shown.pane)
	return err
}
