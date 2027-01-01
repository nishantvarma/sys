// Patience is how long Hold waits for another to let the lock go, as one that
// was stopped never does.
var Patience = 5 * time.Second

// Hold reads the desk of a window for do, and holds a lock on the folder of
// the desks till that has returned, so that of two who edit at once neither
// loses what the other wrote.
func Hold(window string, do func(*Desk) error) error {
	in := filepath.Dir(state.Path("desk", window))
	if err := os.MkdirAll(in, 0o755); err != nil {
		return err
	}
	lock, err := os.Open(in)
	if err != nil {
		return err
	}
	defer lock.Close()
	for till := time.Now().Add(Patience); ; time.Sleep(time.Millisecond) {
		err := syscall.Flock(int(lock.Fd()),
			syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if time.Now().After(till) {
			return fmt.Errorf("another holds the lock on %s", in)
		}
	}
	d, err := Load(window)
	if err != nil {
		return err
	}
	return do(d)
}
