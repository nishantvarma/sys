// lookat opens what text names, said in folder dir, as a right press on
// a text opens it: it is handed to p, as in any pane (plumb). In the
// frame p runs as the frame's programs do, outside tmux and told the
// frame's window, so that e and o ask the window for what it shows, the
// lens view's source tab for a file and fm for a folder, the eye going
// there, and open beside what it does not (`sh/o:/fn folder/`).
func (v *window) lookat(text, dir string) {
	if text == "" {
		return
	}
	if !v.frame {
		plumb(text)
		return
	}
	c := exec.Command("p", "-")
	c.Stdin = strings.NewReader(text)
	c.Dir, c.Env = dir, v.s.env
	if c.Start() == nil {
		go c.Wait()
	}
}
