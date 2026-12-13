// handon hands text, read in folder dir, to the shell at its prompt by p -a
// (`sh/p:/the shell takes it/`). p, told the window, asks it through studio to
// paste (hand); with no terminal left, p -a is told of no window, and studio
// hands the text to tmux's shell.
func (s *studio) handon(text, dir string) {
	t := s.panes[s.panel]
	switch {
	case text == "":
	case t == nil || t.term == nil || t.gone:
		plumb(text, "-a")
	default:
		c := exec.Command("p", "-a", "-")
		c.Stdin = strings.NewReader(text)
		c.Dir, c.Env = dir, s.env
		if c.Start() == nil {
			go c.Wait()
		}
	}
}
