func (t *typist) run(f *os.File) {
	for {
		select {
		case <-t.wake:
		case <-t.gone:
			return
		}
		t.mu.Lock()
		q := t.q
		t.q = nil
		t.mu.Unlock()
		for _, b := range q {
			f.Write(b)
		}
	}
}
