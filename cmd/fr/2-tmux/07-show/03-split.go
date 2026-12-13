// split shows a tab with those its slot shows (only), the eye on it, and sets
// @fr-down, whether the panel's terminals stand one above another or side by
// side (way).
func (w window) split(tp tabPane, down bool) error {
	stand := ""
	if down {
		stand = "1"
	}
	if err := set("-w", w.id, "@fr-down", stand); err != nil {
		return err
	}
	tps, err := w.tabsOf(tp.slot)
	if err != nil {
		return err
	}
	if err := w.only(append(w.shows(tps), tp)...); err != nil {
		return err
	}
	_, err = tmux("select-pane", "-t", tp.pane)
	return err
}
