// pay takes n from what is left of the megabyte, and is false once it is
// spent, why then saying the read stopped at p.
func (s *listing) pay(n int64, p string) bool {
	if s.left -= n; s.left < 0 {
		s.why = fmt.Errorf("over a megabyte, read to %s", p)
	}
	return s.why == nil
}
