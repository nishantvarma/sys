// fact is what a format says of a pane, or of a window's pane with the eye.
func fact(at, format string) (string, error) {
	return tmux("display", "-p", "-t", at, format)
}
