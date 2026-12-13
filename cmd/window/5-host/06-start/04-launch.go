// launch starts what runs in a pane, run, at the other end of a pipe
// speaking -s, told its slot in $FR and the frame's window, none, in
// $FR_WINDOW, which is how fr knows a program is in the window's frame
// (`cmd/fr/3-verbs/02-ask/02-windowed.go`). It runs on a pty of the pane's
// own, as tmux does: the pty is its error and controlling terminal, its
// console, where the commands it runs write (`doc/design/view.md:/console/`).
// The console waits behind the program's view, and comes to the front while
// what the program runs writes there (printed).
func (s *fr) launch(p *pane, run string) error {
	args := append(strings.Fields(run), "-s")
	c := exec.Command(args[0], args[1:]...)
	c.Env = append(slices.Clip(s.env), "FR="+p.name)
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
		err := outline.Hear(from, func(m outline.Msg) {
			s.events <- news{p: p, m: &m}
		})
		if err != nil {
			log.Print(err)
		}
		c.Wait()
		p.pty.Close() // so the console's Read under way ends
		s.events <- news{p: p, ended: true}
	}()
	return nil
}
