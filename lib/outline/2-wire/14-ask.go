// Ask sends a prompt and waits for its answer; keys meanwhile are the
// view's own, typing the line.
func (s *stream) Ask(prompt, def string) (string, bool) {
	if s.out.Encode(Msg{Ask: &Ask{Prompt: prompt, Def: def}}) != nil {
		return "", false
	}
	for m := range s.in {
		if m.Answer != nil {
			return m.Answer.Text, m.Answer.OK
		}
	}
	return "", false
}
