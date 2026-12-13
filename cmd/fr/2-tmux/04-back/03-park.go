// park starts a tab out of sight, in a window of its own in the back session.
// env tells its program the slot and window (told), which it keeps while it
// waits (state.Pane). A tab named "" is named by its pane's id. The pane stays
// dead when its program ends, for closeVerb, which its window runs. All this
// is told in the breath that makes it, for a program may end as it starts.
// With no -d the new window is the one that set means, and nobody looks at the
// back session.
func (w window) park(dir, slot, name string, cmd, env []string) (string,
	error) {
	end, err := w.closes()
	if err != nil {
		return "", err
	}
	wait, err := w.backed()
	if err != nil {
		return "", err
	}
	args := slices.Concat([]string{"new-window", "-t", "=" + w.back() +
		":", "-P", "-F", "#{pane_id}", "-c", dir}, env, cmd)
	for _, o := range [][2]string{{"@slot", slot},
		{"@tab", cmp.Or(name, "#{pane_id}")}, {"@frame", w.id},
		{"remain-on-exit", "on"}} {
		args = append(args, ";", "set", "-pF", o[0], o[1])
	}
	args = append(args, ";", "set-hook", "-w", "pane-died", end)
	p, err := tmux(args...)
	if err != nil {
		return "", err
	}
	if wait != "" {
		tmux("kill-pane", "-t", wait)
	}
	return p, nil
}
