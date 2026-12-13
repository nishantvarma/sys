// take says the word at cell at of terminal p to cur, as a left click does in
// tmux (click -c), and tells the window when c has (handle). A word that names
// nothing is not said, and marks, these and gone are plain words there
// (`sh/click:/prose=1/`).
func (s *fr) take(p *pane, at image.Point) *taken {
	word := marks(p.term, wordat(p.term, at))
	if word == "" {
		return nil
	}
	c := exec.Command("sh", "-c", `[ "$(c -k "$1")" ] && c "$1"`, "c",
		word)
	c.Dir, c.Env = s.folder(p), append(slices.Clip(s.env), "prose=1")
	if c.Start() != nil {
		return nil
	}
	w := &taken{p, at.Add(image.Pt(0, p.term.Kept())), word, ""}
	go func() {
		if c.Wait() == nil {
			s.events <- news{took: w}
		}
	}()
	return w
}
