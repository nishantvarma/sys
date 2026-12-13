// hide stows the panel's panes, their room going to the slots above. The
// window keeps them in order, @studio-hidden, for unhide.
func (t *tmux) hide(win, slot string) error {
	out, err := t.run("list-panes", "-t", win, "-f",
		"#{==:#{@slot},"+slot+"}", "-F", "#{pane_id}")
	if err != nil {
		return err
	}
	panes := strings.Fields(out)
	if err := t.stow(win, panes); err != nil {
		return err
	}
	_, err = t.run("set", "-w", "-t", win, "@studio-hidden",
		strings.Join(panes, " "))
	return err
}
