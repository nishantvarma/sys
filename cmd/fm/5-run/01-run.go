// run is fm on the terminal: on a screen of its own, and the shell's screen
// back when fm is done.
func (m *fm) run() error {
	t, err := tty.Open(tty.Focus, tty.Keys, tty.Mouse, tty.Paste)
	if err != nil {
		return err
	}
	defer t.Close()
	m.t, m.ui = t, view.New(t, userHome)
	catchInterrupt()
	m.title()
	m.loop()
	return nil
}
