// run is ed on the terminal: on a screen of its own, and the shell's
// screen back when ed is done.
func (e *editor) run() error {
	t, err := tty.Open(tty.Keys, tty.Mouse, tty.Paste, tty.Shape)
	if err != nil {
		return err
	}
	defer t.Close()
	e.t, e.ui = t, &term{t: t}
	e.loop()
	return nil
}
