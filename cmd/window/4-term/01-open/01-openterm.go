// A terminal in the window is a pty and a screen, st's, as lib/vt keeps it. A
// frame's shell slot runs a shell on one, and each program has one behind its
// view, its console (`doc/design/view.md:/console/`). 8-window draws its rows
// as strips and hands it the keys and the mouse, as st does.

// openterm starts a shell in pane p on a pty, as st does, in the frame's
// folder and its programs' environment, with st's TERM (terminal), and its own
// name in $FR_TAB, as tmux says a pane's in $TMUX_PANE. Given run, it runs
// that instead: one word through the shell, more as a command and its
// arguments, as tmux's new-window does (`cmd/fr/2-tmux/07-show/07-newtab.go`).
// The terminal ends when the shell does, though a job the shell left holds the
// pty.
func (s *fr) openterm(p *pane, run []string) error {
	sh := shell()
	c := exec.Command(sh)
	switch {
	case len(run) == 1:
		c = exec.Command(sh, "-c", run[0])
	case len(run) > 1:
		c = exec.Command(run[0], run[1:]...)
	}
	c.Dir, c.Env = s.dir, append(slices.Clip(s.env), "FR_TAB="+p.tab)
	t, gone, err := s.terminal(p, c)
	if err != nil {
		return err
	}
	p.cmd, p.term = c, t
	go func() {
		c.Wait()
		p.pty.Close() // so the Read under way ends
	}()
	go func() {
		<-gone
		s.events <- news{p: p, ended: true}
	}()
	return nil
}
