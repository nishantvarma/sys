// does does what studio asked of the window (state.Asked), by its verb,
// and says what the window answers, or why it does not: text handed to
// the panel's shell, or none there to take it (hand); the panel hidden,
// shown, or, with no word, turned (hide), and no other word taken; a
// slot's tabs turned, a terminal made saying its name, or, with no word,
// the frame's said (turn, listed); a slot read, as text (textOf), a
// terminal's hist then its screen, as tmux captures a pane's; and words
// sent to one (sent), a name that is no slot's or tab's, or a pane that
// takes no text, the error (paneOf)
func (s *studio) does(a *state.Asked) (string, error) {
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
		if len(a.Words) == 0 {
			return s.listed(), nil
		}
		return s.turn(a.Slot, a.Words)
	case "read", "send":
		p := s.paneOf(a.Slot)
		switch {
		case p == nil:
			return "", errors.New("no slot or tab " + a.Slot)
		case a.Verb == "read":
			return textOf(p.strips()), nil
		case !p.sent(text):
			return "", errors.New(a.Slot + " takes no text")
		}
		return "", nil
	}
	return "", errors.New("no verb " + a.Verb)
}
