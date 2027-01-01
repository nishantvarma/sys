// own makes the window the one outside tmux, none, for its life. It takes the
// lock beside its socket and holds it until the process ends, however it ends.
// Then it removes what a window before it left, which would read as this
// one's: the programs out of sight, the socket, what was chosen, where you
// were, and what its terminals had said. What eds held unsaved in it goes to
// gone, as when an ed ends (`cmd/ed/7-loop/19-lose.go`). cur stays, for fr -w
// says it first. A lock already held is an error, for a window runs already,
// and fr -w hands that window what it opens
// (`cmd/fr/2-verbs/06-window/01-windowverb.go`).
func (s *host) own() error {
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
	take := exec.Command("take")
	for _, f := range state.Unsaved("none") {
		take.Args = append(take.Args, state.Text("none", f))
	}
	take.Env = state.Outside()
	take.Run()
	for _, kind := range []string{"unseen", "socket", "these", "prev",
		"said"} {
		os.RemoveAll(state.Path(kind, "none"))
	}
	return nil
}
