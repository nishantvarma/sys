// AskKey sends a prompt and waits for nothing: the answer comes as any key
// does, to whoever reads the keys, in ol a goroutine of its own.
func (s *stream) AskKey(prompt string) {
	s.out.Encode(msg{Ask: &ask{Prompt: prompt, Key: true}})
}
