// hand sends text to the panel's terminal, as fr hand asks
// (`cmd/fr/3-verbs/10-hand/01-handverb.go`): p %panel, and o %panel where a
// shell waits for Return, in one step. It shows the panel if it is hidden. A
// program there that talks runs it, and the eye stays. A shell at its prompt
// (prompting) is given it after a space, and the eye goes there, for Return.
// Any other program would read the text as its keys, so that is an error, as
// in tmux (`cmd/fr/3-verbs/10-hand/02-handed.go`).
func (s *fr) hand(text string) error {
	t := s.panes[s.panel]
	switch {
	case t == nil || t.term == nil || t.gone, s.busy(t) != "":
		return errors.New("no shell at its prompt")
	case text == "":
	case t.talks:
		s.bring(s.panel, t)
		t.sent(text)
	default:
		s.show(s.panel, t)
		t.sent(" " + strings.TrimSuffix(text, "\n"))
	}
	return nil
}
