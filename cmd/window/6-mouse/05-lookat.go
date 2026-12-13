// lookat hands text, read in folder dir, to click (plumb). In the
// frame, click runs as the frame's programs do, outside tmux and told the
// frame's window, so e and o ask the window to show what it can, a file in the
// lens view's edit tab and a folder in fm, the eye going there, and open
// beside what it cannot (`sh/o:/what a frame shows is said/`).
func (s *fr) lookat(text, dir string) {
	plumb(text, dir, s.env)
}
