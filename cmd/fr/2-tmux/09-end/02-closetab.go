// closeTab ends tps[at], the next tab in its place first (yield). The tab
// leaves its slot and tab line before the kill, for the kill ends fr too when
// fr runs in that tab's own shell, as X % does.
func (w window) closeTab(tps []tabPane, at int) error {
	if err := w.yield(tps, at); err != nil {
		return err
	}
	tp := tps[at]
	if _, err := tmux("set", "-pu", "-t", tp.pane, "@slot"); err != nil {
		return err
	}
	if err := w.bars(tp.slot); err != nil {
		return err
	}
	_, err := tmux("kill-pane", "-t", tp.pane)
	return err
}
