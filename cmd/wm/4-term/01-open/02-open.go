// open starts c on a pty of p's, of so many letters by rows, and a view at the
// other end of a pipe as well. The news of its end comes once all it said has
// come, but a job that it left, and that holds the pty, is not waited for.
func (s *host) open(p *program, c *exec.Cmd, cols, rows int) error {
	view := tree.Views.MatchString(p.run.Text)
	var to io.Writer
	var from io.Reader
	var err error
	if view {
		if to, err = c.StdinPipe(); err != nil {
			return err
		}
		if from, err = c.StdoutPipe(); err != nil {
			return err
		}
	}
	t, gone, err := s.terminal(p, c, cols, rows)
	if err != nil {
		return err
	}
	if p.cmd = c; view {
		p.out, p.cons = json.NewEncoder(to), t
	} else {
		p.term = t
	}
	go func() {
		if view {
			err := tree.Hear(from, func(m tree.Msg) {
				s.events <- news{p: p, m: &m}
			})
			if err != nil {
				log.Print(err)
			}
		}
		c.Wait()
		select {
		case <-gone:
		case <-time.After(100 * time.Millisecond):
		}
		p.pty.Close()
		<-gone
		s.events <- news{p: p, ended: true}
	}()
	return nil
}
