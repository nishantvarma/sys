// died is a tab that ended in its slot's place, and stayed there, dead,
// for this: the next live tab of the slot takes its place (next), which
// parks it out of sight, where it goes as the slot's tabs are next read
// (tabsOf); with none, it goes here, and the slot's room with it, as a
// pane's that ends. One shown with live tabs of its slot goes here too,
// they taking its room (beside); and so does one still in the window
// once the next is shown, as when two end at one time, and another's
// end has brought the next in already. The eye it had stays in its
// slot, on the tab in its place (place).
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
