// prompting is whether a terminal's shell waits at its prompt, as studio
// asks tmux (hand): the program in the foreground of its pty is the shell
func (s *studio) prompting(p *pane) bool {
	return p.running() == filepath.Base(shell())
}
