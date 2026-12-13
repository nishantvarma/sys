// backed makes the back session if there is none. A session needs a
// window, so it starts with a placeholder, whose pane is returned for the
// caller to kill once a tab is in. It returns "" if the session exists, or
// another verb made it first.
func (t *tmux) backed(win string) (string, error) {
	b := back(win)
	if _, err := t.run("has-session", "-t", "="+b); err == nil &&
		(!t.dry || t.made) {
		return "", nil
	}
	t.made = true
	wait, err := t.run("new-session", "-d", "-s", b, "-P", "-F",
		"#{pane_id}")
	if err != nil {
		if _, e := t.run("has-session", "-t", "="+b); e == nil {
			return "", nil
		}
		return "", err
	}
	return wait, nil
}
