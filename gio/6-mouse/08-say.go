// say says text to cur from folder dir, as a left press on a word does in
// tmux (p -c): fm and ed, following cur, go where it names
func (s *studio) say(text, dir string) {
	if text == "" {
		return
	}
	c := exec.Command("c", text)
	c.Dir, c.Env = dir, s.env
	if c.Start() == nil {
		go c.Wait()
	}
}
