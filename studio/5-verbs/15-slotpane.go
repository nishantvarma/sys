// slotPane is the pane of window win that carries a slot's name, @slot
// (open), the tab in the slot's place (place); else the pane of a tab by
// that name, @tab, wherever in the frame it waits. tmux lists only the
// panes that are there, so the name of a pane that ended went with it.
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
