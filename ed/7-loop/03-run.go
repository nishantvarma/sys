// run is ed on the terminal: a screen of its own, a paste as one key, the
// keys that move sent as xterm sends them, the mouse its own, and the
// shell's screen back when it is done.
func (e *editor) run() error {
	t, err := tty.New()
	if err != nil {
		return err
	}
	e.t = t
	e.ui = &term{t: t}
	e.wake()
	t.Write(tty.AltOn + tty.PasteOn + tty.KeysOn)
	t.Mouse()
	defer func() {
		t.Write(tty.MouseOff + tty.KeysOff + tty.PasteOff + tty.AltOff)
		t.Write(tty.Cnorm + tty.CurReset)
		t.Flush()
		t.Close()
	}()
	e.loop()
	return nil
}
