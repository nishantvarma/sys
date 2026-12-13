// died handles a tab that ended in its slot's place and stayed, dead. The
// next live tab takes its place, and the dead pane goes out of sight, where
// tabsOf kills it. With no live tab left, or live tabs of its slot shown
// beside it, or when it is still in the window once the next is shown (two
// ended at once), it is killed here, and its room goes with it. The eye it
// had stays in its slot.
func (t *tmux) died(win, pane string) error {
	slot, _ := t.run("display", "-p", "-t", pane, "#{@slot}")
	tps, err := t.tabsOf(win, slot)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(tps, func(tp tabPane) bool {
		return tp.pane == pane
	})
	if n, ok := next(tps, max(at, 0)); ok && at >= 0 &&
		!beside(tps, win, pane) {
		if err := t.show(win, slot, n, pane); err != nil {
			return err
		}
	}
	if w, _ := t.run("display", "-p", "-t", pane,
		"#{window_id}"); w != win {
		return nil // traded away, and gone as the tabs were read
	}
	if _, err := t.run("kill-pane", "-t", pane); err != nil {
		return err
	}
	if err := t.bars(win, slot); err != nil || at < 0 || !tps[at].eye {
		return err
	}
	if tps, err = t.tabsOf(win, slot); err != nil {
		return err
	}
	if at := place(tps, win, ""); at >= 0 {
		_, err = t.run("select-pane", "-t", tps[at].pane)
	}
	return err
}
