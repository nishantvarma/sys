func (s *stream) Wake() {
	select {
	case s.wake <- struct{}{}:
	default: // one waits already
	}
}
