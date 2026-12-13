// stow puts panes of the window out of sight, a window each in the back
// session.
func (w window) stow(panes []string) error {
	if len(panes) == 0 {
		return nil
	}
	wait, err := w.backed()
	if err != nil {
		return err
	}
	for _, pane := range panes {
		if _, err := tmux("break-pane", "-d", "-s", pane, "-t",
			"="+w.back()+":"); err != nil {
			return err
		}
	}
	if wait != "" {
		tmux("kill-pane", "-t", wait)
	}
	return nil
}
