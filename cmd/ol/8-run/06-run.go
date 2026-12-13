// run is ol on the terminal.
func (l *lensing) run() error {
	t, err := tty.Open(tty.Focus, tty.Keys, tty.Mouse, tty.Paste)
	if err != nil {
		return err
	}
	defer t.Close()
	home, _ := os.UserHomeDir()
	l.t, l.ui = t, view.New(t, home)
	return l.loop()
}
