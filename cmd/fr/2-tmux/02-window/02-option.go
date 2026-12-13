// option is what the window keeps under a name, or "" for nothing.
func (w window) option(name string) string {
	kept, _ := tmux("show", "-wqv", "-t", w.id, name)
	return kept
}
