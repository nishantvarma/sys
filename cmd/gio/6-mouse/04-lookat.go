// lookat hands text, read in folder dir, to p, as plumb does. In the frame, p
// runs as the frame's programs do, outside tmux and told the frame's window,
// so e and o ask the window to show what it can, a file in the lens view's
// source tab and a folder in fm, the eye going there, and open beside what it
// cannot (`sh/o:/fn folder/`).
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
