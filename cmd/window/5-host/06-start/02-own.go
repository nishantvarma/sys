// own makes the window the one outside tmux, none, for its life. It takes the
// lock beside its socket and holds it until the process ends, however it ends.
// Then it removes what a window before it left, which would read as this
// one's: the unsaved file and text, the tabs out of sight, the socket, what
// was chosen, where you were, and what its terminals had said. cur stays, for
// fr -w says it first. A lock already held is an error, for a window runs
// already, and fr -w hands that window what it opens
// (`cmd/fr/3-verbs/05-window/01-windowverb.go`).
func (s *fr) own() error {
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
	// what ed held unsaved in it goes to gone, as when ed ends
	// (`cmd/ed/7-loop/20-lose.go`)
	if state.Read(state.Path("unsaved", "none")) != "" {
		c := exec.Command("take", state.Path("text", "none"))
		c.Env = state.Outside()
		c.Run()
	}
	for _, kind := range []string{"unsaved", "unseen", "text", "socket",
		"these", "prev", "said"} {
		os.RemoveAll(state.Path(kind, "none"))
	}
	return nil
}
