// typist is what a terminal sends the program on it, queued without a
// bound and written to the pty by a goroutine of its own until the pty
// is gone, so that a key, a paste or an answer vt makes never waits on a
// program slow to read, nor the window with it (vt.New)
type typist struct {
	mu   sync.Mutex
	q    [][]byte
	wake chan struct{} // holds one: something is queued
	gone chan struct{}
}
