// typist queues, without a bound, what a terminal sends the program on it, and
// a goroutine of its own writes the queue to the pty until the pty is gone. So
// a key, a paste or an answer vt makes never waits on a program slow to read,
// and neither does the window (vt.New). It notes that a return was typed.
type typist struct {
	p    *program
	mu   sync.Mutex
	q    [][]byte
	wake chan struct{} // holds one when something is queued
	gone chan struct{}
}
