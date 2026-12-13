// Window starts the program window and returns the view at its other end.
// done closes its input, which ends the window, and waits for it.
func Window() (v View, done func() error, err error) {
	c := exec.Command("window")
	in, err := c.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	out, err := c.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	c.Stderr = os.Stderr
	if err := c.Start(); err != nil {
		return nil, nil, err
	}
	done = func() error {
		in.Close()
		return c.Wait()
	}
	return Stream(out, in), done, nil
}
