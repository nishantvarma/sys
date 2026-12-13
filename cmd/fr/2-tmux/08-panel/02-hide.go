// hide stows the panel's panes, their room going to the slots above. The
// window keeps them in order, @fr-hidden, for unhide.
func (w window) hide(slot string) error {
	out, err := tmux("list-panes", "-t", w.id, "-f",
		"#{==:#{@slot},"+slot+"}", "-F", "#{pane_id}")
	if err != nil {
		return err
	}
	panes := strings.Fields(out)
	if err := w.stow(panes); err != nil {
		return err
	}
	if err := set("-w", w.id, "@fr-hidden",
		strings.Join(panes, " ")); err != nil {
		return err
	}
	return w.unsee()
}
