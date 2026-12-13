// AskKey sends a prompt and waits for nothing: the answer comes as any key
// does (Key).
func (s *stream) AskKey(prompt string) {
	s.out.Encode(Msg{Ask: &Ask{Prompt: prompt, Key: true}})
}
