func (s *stream) Copy(text string) error {
	return s.out.Encode(msg{Copy: &clip{text}})
}
