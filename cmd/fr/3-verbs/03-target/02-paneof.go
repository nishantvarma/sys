// paneOf is the pane of the tab called name, wherever it waits, for a tab's
// name means one tab whichever its slot shows; else what the slot of that name
// shows.
func paneOf(name string) (string, error) {
	win, err := target()
	if err != nil {
		return "", err
	}
	t := &tmux{}
	out, err := t.run("list-panes", "-a", "-f", "#{&&:#{==:#{@frame},"+
		win+"},#{==:#{@tab},"+name+"}}", "-F", "#{pane_id}")
	if err != nil {
		return "", err
	}
	if p, _, _ := strings.Cut(out, "\n"); p != "" {
		return p, nil
	}
	return slotPane(t, win, name)
}
