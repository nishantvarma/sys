// closeVerb is what the window runs as a pane of the frame ends (open). A
// tab's pane stays dead, and its place goes to the next tab (died). When
// the face, fm, ends, the frame ends with it: each slot's program is
// killed, and each shell at its prompt, in the window or out of sight.
// What stays is the shell the frame was laid out around, @studio-here, and
// any shell or terminal running a command; those out of sight come back to
// the window, plain again (plain). But if ed still names a file it holds
// unsaved, fm ended other than by its q, which takes the name away
// (`cmd/fm/3-main/32-quit.go`), as in a crash: the frame stays for ed to save,
// and says so.
func closeVerb(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: studio close window pane")
	}
	win, ended := args[0], args[1]
	t := &tmux{}
	if dead, _ := t.run("display", "-p", "-t", ended,
		"#{pane_dead}"); dead == "1" {
		return t.died(win, ended)
	}
	face, err := t.run("show", "-wqv", "-t", win, "@studio-face")
	if err != nil || face != ended {
		return nil
	}
	if f := state.Read(state.Path("unsaved", win)); f != "" {
		say := "fm ended while ed holds " + filepath.Base(f) +
			" unsaved: save it, then close the window"
		t.run("display-message", "-t", win, say)
		return nil
	}
	out, err := t.run("list-panes", "-a", "-f", "#{==:#{@frame},"+win+"}",
		"-F", "#{pane_id} #{window_id} #{pane_dead} #{@slot}"+
			" #{pane_current_command} #{pane_start_command}")
	if err != nil {
		return nil
	}
	sh, _ := t.run("show", "-gv", "default-shell")
	here, _ := t.run("show", "-wqv", "-t", win, "@studio-here")
	panel, _ := t.run("show", "-wqv", "-t", win, "@studio-panel")
	var ends []string
	stays, home := false, true
	for _, l := range strings.Split(out, "\n") {
		f := strings.SplitN(l, " ", 6)
		if len(f) == 5 { // a shell's start command, none, trimmed off
			f = append(f, "")
		}
		if len(f) < 6 {
			continue
		}
		pane, at, dead, slot, cmd, start := f[0], f[1], f[2], f[3],
			f[4], f[5]
		// a slot's program was started in its pane, and a shell was
		// not: one at its prompt runs nothing but itself
		if dead == "1" || pane != here && (cmd == filepath.Base(sh) ||
			start != "" && slot != panel) {
			ends = append(ends, pane)
			continue
		}
		stays = true
		if at != win {
			_, err := t.run("join-pane", "-d", "-s", pane, "-t",
				win)
			home = home && err == nil
		}
	}
	for _, pane := range ends {
		t.run("kill-pane", "-t", pane) // a kill runs no hook
	}
	if home {
		t.run("kill-session", "-t", "="+back(win))
	}
	if stays {
		plain(t, win)
	}
	return nil
}
