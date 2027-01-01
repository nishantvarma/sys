func (t *typist) Write(b []byte) (int, error) {
	t.p.entered = t.p.entered || bytes.ContainsRune(b, '\r')
	t.mu.Lock()
	t.q = append(t.q, slices.Clone(b))
	t.mu.Unlock()
	select {
	case t.wake <- struct{}{}:
	default:
	}
	return len(b), nil
}
