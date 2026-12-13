// backed makes the back session if there is none. A session needs a
// window, so it starts with a placeholder, whose pane is returned for the
// caller to kill once a tab is in. It returns "" if the session exists, or
// another verb made it first.
func (w window) backed() (string, error) {
	b := w.back()
	if _, err := tmux("has-session", "-t", "="+b); err == nil {
		return "", nil
	}
	wait, err := tmux("new-session", "-d", "-s", b, "-P", "-F",
		"#{pane_id}")
	if err != nil {
		if _, e := tmux("has-session", "-t", "="+b); e == nil {
			return "", nil
		}
		return "", err
	}
	return wait, nil
}
