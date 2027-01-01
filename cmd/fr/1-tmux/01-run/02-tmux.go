// tmux runs one tmux command (together).
func tmux(args ...string) (string, error) { return together(args) }
