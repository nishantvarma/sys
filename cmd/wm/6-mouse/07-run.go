// run runs a command of sys's in folder dir, with text on its stdin, and does
// not wait. It is outside tmux and told the window, as what the desk runs is.
func (s *host) run(text, dir, name string, args ...string) {
	c := exec.Command(name, args...)
	c.Stdin, c.Dir, c.Env = strings.NewReader(text), dir, s.env
	tree.Start(c)
}
