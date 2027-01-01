// start runs what a pane is to run (desk.Command), told what the window tells
// it (`cmd/wm/4-term/01-open/01-start.go`). The pane stays as its program
// ends, and tells fr so (told); and of one that is due a pipe, which has no
// $TMUX, tells the first thing that it says. A name of the desk is never put
// in a command, or in a format of tmux's.
func (h *host) start(p *pane) error {
	do, at := "respawn-pane", p.id
	if at == "" { // and then the new window is the one at hand there
		do, at = "new-window", back(h.id)
	}
	run := []string{do, "-t", at, "-c", p.dir, "-e", "FR_WINDOW=" + h.id,
		"-e", "card=" + p.under}
	if !desk.Terminal(p.run.Text) {
		run = append(run, "-e", "FR="+p.run.Path())
	}
	run = append(run, desk.Command(p.run.Text)...)
	p.name = p.run.Path()
	fr := "FR_WINDOW=" + h.id + " fr "
	all := [][]string{run,
		set(at, "@name", p.name),
		set(at, "remain-on-exit", "on"),
		set(at, "remain-on-exit-format", ""),
		{"set-hook", "-p", "-t", at, "pane-died",
			"run-shell -b '" + fr + "ended #{hook_pane}'"},
	}
	if p.due {
		all = append(all, []string{"pipe-pane", "-t", at,
			"head -c1 | grep -q . && TMUX=#{socket_path} " + fr +
				"said #{pane_id}"})
	}
	out, err := together(append(all, []string{"display", "-p", "-t", at,
		"#{pane_id} #{pane_pid}"})...)
	p.id, p.pid, _ = strings.Cut(out, " ")
	return err
}
