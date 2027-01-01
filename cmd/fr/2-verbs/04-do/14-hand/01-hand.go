// hand gives text to the terminal that a hand means, as the window does
// (`cmd/wm/6-mouse/08-handed.go`). Here that is a pane that you marked, or
// else the first that shows, or else the first there is, which shows then. A
// program there that talks runs the text; to your shell the eye goes, too.
func (h *host) hand(text string) error {
	if p := marked(); p != nil {
		return cmp.Or(h.by(p.id), p).handed(text)
	}
	word, r := "go", desk.Run{}
	if i := slices.IndexFunc(h.panes, (*pane).isTerminal); i >= 0 {
		p := h.panes[i]
		if err := p.takes(); err != nil {
			return err
		}
		if r = p.run; p.talks() {
			word = "show"
		}
	} else { // none has run yet, and one does as it shows
		var err error
		if r, err = h.desk.Shell(); err != nil {
			return err
		}
	}
	eye, err := h.does(word, "", r)
	if err == nil {
		err = h.pour(eye)
	}
	if err != nil {
		return err
	}
	return h.pane(r).handed(text)
}
