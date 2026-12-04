// handon hands text, said in folder dir, to the shell at its prompt, a
// middle press's do, as p -a does it (`sh/p:/the shell takes it/`): told
// the window, p asks it, through studio, to paste (hand); with no
// terminal left p -a is told no window, and studio hands it to tmux's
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
