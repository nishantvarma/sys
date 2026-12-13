// slotPane is the pane in the place of the slot called name.
func slotPane(t *tmux, win, name string) (string, error) {
	tps, err := t.tabsOf(win, name)
	if err != nil {
		return "", err
	}
	if at := place(tps, win, ""); at >= 0 {
		return tps[at].pane, nil
	}
	return "", fmt.Errorf("no slot or tab %s in window %s", name, win)
}
