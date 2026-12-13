// set sets options, each a name and its value, on a pane, -p, or a window, -w.
func set(kind, at string, options ...string) error {
	for i := 0; i < len(options); i += 2 {
		if _, err := tmux("set", kind, "-t", at, options[i],
			options[i+1]); err != nil {
			return err
		}
	}
	return nil
}
