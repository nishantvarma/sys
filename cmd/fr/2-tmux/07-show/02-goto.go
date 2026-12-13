// goTo puts a tab in its slot's place (show), and the eye on it.
func (w window) goTo(tp tabPane) error {
	if err := w.show(tp); err != nil {
		return err
	}
	_, err := tmux("select-pane", "-Z", "-t", tp.pane)
	return err
}
