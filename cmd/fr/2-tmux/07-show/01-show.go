// show puts a tab in its slot, alone, and the eye stays where it is. One in
// sight stays as it stands, and one that the hidden panel hid comes back with
// those beside it (shows).
func (w window) show(tp tabPane) error {
	tps, err := w.tabsOf(tp.slot)
	if err != nil {
		return err
	}
	ps := w.shows(tps)
	if tabAt(ps, tp.pane) < 0 {
		ps = []tabPane{tp}
	}
	return w.only(ps...)
}
