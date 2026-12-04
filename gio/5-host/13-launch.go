// launch starts what runs in a pane, run, at the other end of a pipe
// speaking -s, its view this window, told its slot ($STUDIO), and on a
// pty of the pane's own, as tmux starts a pane's program on one: its
// error and its controlling terminal, its console, where what it runs
// runs (`design/view:/console/`). The console waits behind the
// program's view, and comes to the front while what it runs writes
// there (handle)
func (s *studio) launch(p *pane, run string) error {
	args := append(strings.Fields(run), "-s")
	c := exec.Command(args[0], args[1:]...)
	c.Env = append(slices.Clip(s.env), "STUDIO="+p.name)
	c.Dir = s.dir
	to, err := c.StdinPipe()
	if err != nil {
		return err
	}
	from, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	cons, _, err := s.terminal(p, c)
	if err != nil {
		return err
	}
	p.cmd, p.out, p.cons = c, json.NewEncoder(to), cons
	go func() {
		feed(from, func(m in) { s.events <- news{p: p, m: &m} })
		c.Wait()
		p.pty.Close() // which ends the console's Read under way
		s.events <- news{p: p, ended: true}
	}()
	return nil
}
