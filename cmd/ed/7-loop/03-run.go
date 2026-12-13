// run is ed on the terminal: on a screen of its own, and the shell's
// screen back when ed is done.
func (e *editor) run() error {
	t, err := tty.New()
	if err != nil {
		return err
	}
	e.t = t
	e.ui = &term{t: t}
	e.wake()
	t.Write(tty.AltOn + tty.KeysOn)
	t.Mouse()
	t.Paste()
	defer func() {
		t.Write(tty.MouseOff + tty.KeysOff + tty.PasteOff + tty.AltOff)
		t.Write(tty.Cnorm + tty.CurReset)
		t.Flush()
		t.Close()
	}()
	e.loop()
	return nil
}
