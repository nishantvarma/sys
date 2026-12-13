// slotPane is the pane in the place of the slot called name, else the pane
// of a tab so named, wherever it waits.
func slotPane(t *tmux, win, name string) (string, error) {
	tps, err := t.tabsOf(win, name)
	if err != nil {
		return "", err
	}
	if at := place(tps, win, ""); at >= 0 {
		return tps[at].pane, nil
	}
	out, err := t.run("list-panes", "-a", "-f", "#{&&:#{==:#{@frame},"+
		win+"},#{==:#{@tab},"+name+"}}", "-F", "#{pane_id}")
	if err != nil {
		return "", err
	}
	if p, _, _ := strings.Cut(out, "\n"); p != "" {
		return p, nil
	}
	return "", fmt.Errorf("no slot or tab %s in window %s", name, win)
}
