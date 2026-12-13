// does does what fr asked of the window (state.Asked), by its verb, and
// returns the window's answer, or an error that says why not. read gives a
// terminal's hist then its screen, as tmux captures a pane. A name that is no
// slot's or tab's is an error (paneOf), as is a pane that takes no text.
func (s *fr) does(a *state.Asked) (string, error) {
	text := strings.Join(a.Words, " ")
	switch a.Verb {
	case "hand":
		return "", s.hand(text)
	case "panel":
		if !slices.Contains([]string{"", "hide", "show"}, text) {
			return "", errors.New("panel: hide, show, or no word")
		}
		s.hide(text == "hide" || text == "" && !s.hidden)
		return "", nil
	case "tab":
		return s.turn(a.Slot, a.Words)
	case "read", "type", "force", "label":
		p := s.paneOf(a.Slot)
		switch {
		case p == nil:
			return "", errors.New("no slot or tab " + a.Slot)
		case a.Verb == "read":
			return textOf(p.strips()), nil
		case a.Verb == "label":
			p.label = text
		case a.Verb == "type" && p.busy() != "":
			return "", fmt.Errorf("%s runs in %s", p.busy(),
				a.Slot)
		case !p.sent(text):
			return "", errors.New(a.Slot + " ended")
		}
		return "", nil
	}
	return "", errors.New("no verb " + a.Verb)
}
