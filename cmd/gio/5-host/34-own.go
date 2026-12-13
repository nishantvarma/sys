// own makes the window the one outside tmux, none, for its life. It takes the
// lock beside its socket and holds it until the process ends, however it ends.
// Then it removes the unsaved file, text and socket a window before it left,
// which would read as this one's. cur stays, for studio -w says it first. A
// lock already held is an error, for a window runs already, and studio -w
// hands that window what it opens (`cmd/studio/3-verbs/21-windowverb.go`).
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
