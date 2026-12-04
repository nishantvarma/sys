// pay takes n from what is left of the megabyte for what is at p, an
// entry's path or a file's text, and is false once it is spent, the read
// stopped there, why saying where.
func (s *listing) pay(n int64, p string) bool {
	if s.left -= n; s.left < 0 {
		s.why = fmt.Errorf("over a megabyte, read to %s", p)
	}
	return s.why == nil
}
