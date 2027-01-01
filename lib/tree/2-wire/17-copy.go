func (s *stream) Copy(sel, text string) error {
	return s.out.Encode(Msg{Copy: &Clip{sel, text}})
}
