// handon hands text, read in folder dir, to the shell at its prompt by click
// -a (`sh/click:/the terminal takes it/`), which, told the window, asks it
// through fr to paste (hand); with no terminal left, click -a is told of no
// window, and fr hands the text to tmux's shell.
func (s *fr) handon(text, dir string) {
	t := s.panes[s.panel]
	if t == nil || t.term == nil || t.gone {
		plumb(text, "", nil, "-a")
		return
	}
	plumb(text, dir, s.env, "-a")
}
