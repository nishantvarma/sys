// hand pastes text into the panel's terminal after a space, as studio hand
// asks (`cmd/studio/3-verbs/17-handverb.go`): the panel shows again if hidden,
// the eye goes there, and the text waits for Return. It does so only while the
// shell waits at its prompt, for a program would read the text as its keys
// (prompting); otherwise it is an error, as in tmux
// (`cmd/studio/3-verbs/19-handed.go`).
func (s *studio) hand(text string) error {
	t := s.panes[s.panel]
	if t == nil || t.term == nil || t.gone || !s.prompting(t) {
		return errors.New("no shell at its prompt")
	}
	if text != "" {
		s.show(s.panel, t)
		t.term.Paste(" " + text)
	}
	return nil
}
