// Ask sends a prompt and waits for its answer; keys meanwhile are the
// view's own, typing the line.
func (s *stream) Ask(prompt, def string) (string, bool) {
	if s.out.Encode(msg{Ask: &ask{Prompt: prompt, Def: def}}) != nil {
		return "", false
	}
	for {
		var m msg
		if s.in.Decode(&m) != nil {
			return "", false
		}
		if m.Answer != nil {
			return m.Answer.Text, m.Answer.OK
		}
	}
}
