// hide parks the panes the panel shows out of sight (stow), their room
// going to the slots above, and the window keeps them, @studio-hidden,
// in the order they stood, for the panel to show them again (unhide).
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
