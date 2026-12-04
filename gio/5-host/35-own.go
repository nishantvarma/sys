// own makes the window the one outside tmux, none, for its life: it
// takes the lock beside its socket, which no two windows hold at once,
// and holds it till it ends, when the system lets it go, however it
// ends; then it removes the unsaved, the text and the socket a window
// before it left, which read as this one's would be another's. cur
// stays: studio -w says it first. A lock held is the error, for another
// window runs, and studio -w hands that one what it opens
// (`studio/5-verbs/23-windowverb.go`)
func (s *studio) own() error {
	at := state.Socket()
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(at+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		err = errors.New("another window runs")
	}
	if err != nil {
		lock.Close()
		return err
	}
	s.lock = lock
	for _, kind := range []string{"unsaved", "text", "socket"} {
		os.Remove(state.Path(kind, "none"))
	}
	return nil
}
