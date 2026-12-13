// park starts a tab out of sight, in a window of its own in the back
// session. env tells its program the slot and window (told), which it
// keeps while it waits (state.Pane). A tab named "" is named by its pane's id.
// The pane stays dead when its program ends, for closeVerb.
func (t *tmux) park(win, dir, slot, name string, cmd,
	env []string) (string, error) {
	wait, err := t.backed(win)
	if err != nil {
		return "", err
	}
	args := []string{"new-window", "-d", "-t", "=" + back(win) + ":",
		"-P", "-F", "#{pane_id}", "-c", dir}
	for _, e := range env {
		args = append(args, "-e", e)
	}
	p, err := t.run(append(args, cmd...)...)
	if err != nil {
		return "", err
	}
	if wait != "" {
		t.run("kill-pane", "-t", wait)
	}
	if name == "" {
		name = p
	}
	for _, o := range [][2]string{{"@slot", slot}, {"@tab", name},
		{"@frame", win}, {"remain-on-exit", "on"}} {
		if _, err := t.run("set", "-p", "-t", p, o[0],
			o[1]); err != nil {
			return "", err
		}
	}
	return p, nil
}
