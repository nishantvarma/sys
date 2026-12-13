func (t *tmux) stow(win string, panes []string) error {
	if len(panes) == 0 {
		return nil
	}
	wait, err := t.backed(win)
	if err != nil {
		return err
	}
	for _, pane := range panes {
		if _, err := t.run("break-pane", "-d", "-s", pane, "-t",
			"="+back(win)+":"); err != nil {
			return err
		}
	}
	if wait != "" {
		t.run("kill-pane", "-t", wait)
	}
	return nil
}
