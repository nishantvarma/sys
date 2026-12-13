// unhide brings a tab of the hidden panel back across the bottom at 38%, as
// layout gave it.
func (w window) unhide(tp tabPane) error {
	if _, err := tmux("join-pane", "-d", "-f", "-v", "-l",
		strconv.Itoa(100-golden)+"%", "-s", tp.pane, "-t",
		w.id); err != nil {
		return err
	}
	_, err := tmux("set", "-wu", "-t", w.id, "@fr-hidden")
	return err
}
