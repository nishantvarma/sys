// openterm starts a shell in pane p on a pty, as st starts one: in the
// frame's folder, in the world its programs have, TERM st's (terminal);
// or what run says, one word as a shell reads it, more as a command and
// its arguments, as tmux's new-window runs them
// (`studio/2-term/19-newtab.go`). The shell's end ends the terminal, as
// st ends with its shell, though a job it left holds the pty.
func (s *studio) openterm(p *pane, run []string) error {
	sh := shell()
	c := exec.Command(sh)
	switch {
	case len(run) == 1:
		c = exec.Command(sh, "-c", run[0])
	case len(run) > 1:
		c = exec.Command(run[0], run[1:]...)
	}
	c.Dir, c.Env = s.dir, s.env
	t, gone, err := s.terminal(p, c)
	if err != nil {
		return err
	}
	p.cmd, p.term = c, t
	go func() {
		c.Wait()
		p.pty.Close() // which ends the Read under way
	}()
	go func() {
		<-gone
		s.events <- news{p: p, ended: true}
	}()
	return nil
}
