// died handles a tab that ended and stayed, dead. The next tab takes its place
// (yield), and the dead pane goes out of sight, where tabsOf kills it, as it
// does one that ended there. With none to take it, or when it is still in the
// window once the next is shown (two ended at once), it is killed here, and
// its room goes with it. The eye it had stays in its slot.
func (w window) died(pane string) error {
	slot, _ := fact(pane, "#{@slot}")
	tps, err := w.tabsOf(slot)
	if err != nil {
		return err
	}
	at := tabAt(tps, pane)
	if at >= 0 {
		if err := w.yield(tps, at); err != nil {
			return err
		}
	}
	if in, _ := fact(pane, "#{window_id}"); in != w.id {
		return w.bars(slot) // it went as the tabs were read
	}
	if _, err := tmux("kill-pane", "-t", pane); err != nil {
		return err
	}
	if err := w.bars(slot); err != nil || at < 0 || !tps[at].Eye {
		return err
	}
	if pane, err = w.slotPane(slot); err != nil {
		return nil // it was the slot's last
	}
	_, err = tmux("select-pane", "-t", pane)
	return err
}
