// end ends the frame: each slot's program is killed, and each shell at its
// prompt, in the window or out of sight. What stays is the shell the frame was
// laid out around, @fr-here, and any shell or terminal running a command;
// those out of sight come back to the window, plain again (plain).
func (w window) end() {
	out, err := w.panes("1", "#{pane_id} #{window_id} #{pane_dead}"+
		" #{@slot} #{pane_current_command} #{pane_start_command}")
	if err != nil {
		return
	}
	sh, here, panel := shell(), w.option("@fr-here"), w.panel()
	var ends []string
	stays, home := false, true
	for _, l := range strings.Split(out, NL) {
		// a shell's start command, none, may be trimmed off
		f := append(strings.SplitN(l, " ", 6), "")
		if len(f) < 6 {
			continue
		}
		pane, at, dead, slot, cmd, start := f[0], f[1], f[2], f[3],
			f[4], f[5]
		// a slot's program was started in its pane, and a shell was
		// not: one at its prompt runs nothing but itself
		if dead == "1" || pane != here && (cmd == sh ||
			start != "" && slot != panel) {
			ends = append(ends, pane)
			continue
		}
		stays = true
		if at != w.id {
			_, err := tmux("join-pane", "-d", "-s", pane, "-t",
				w.id)
			home = home && err == nil
		}
	}
	for _, pane := range ends {
		tmux("kill-pane", "-t", pane) // a kill runs no hook
	}
	if home {
		tmux("kill-session", "-t", "="+w.back())
	}
	if stays {
		w.plain()
	}
}
