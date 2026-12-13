// show brings a tab into its slot's place, and the eye to it (bring).
func (t *tmux) show(win, slot string, tp tabPane, from string) error {
	if err := t.bring(win, slot, tp, from); err != nil {
		return err
	}
	_, err := t.run("select-pane", "-Z", "-t", tp.pane)
	return err
}
