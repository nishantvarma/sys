// does does a word that changes the text (desk.Do), and says what that shows,
// where the eye goes too, but close and show leave it where it is. - is what
// was before: to go to, the pane that had the eye, and to show, the tab that
// the group showed. To be full is tmux's own zoom, and the text has none.
func (h *host) does(word, name string, from desk.Run) (at desk.Run,
	err error) {
	do, none := word, errors.New("there is none before")
	switch {
	case word == "full":
		do, h.zooms = "go", true
	case word == "go" && name == "-":
		for _, p := range h.sight() {
			if p.last {
				return p.run, nil
			}
		}
		return at, none
	case word == "show" && name == "-":
		p := h.on(h.sight(), from)
		if p == nil || p.before == "" {
			return at, none
		}
		name = p.before
	}
	h.stays = word == "close" || word == "show"
	at, err = h.desk.Do(do, name, from)
	h.heirs() // a tab that went to another group runs on
	return at, err
}
