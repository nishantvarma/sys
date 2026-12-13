// prompting is whether p's shell waits at its prompt: whether the program in
// the foreground of its pty is the shell (hand).
func (s *studio) prompting(p *pane) bool {
	return p.running() == filepath.Base(shell())
}
