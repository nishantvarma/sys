// New puts stdin in raw mode and returns the driver.
func New() (*Term, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	t := &Term{
		fd:    fd,
		state: state,
		out:   bufio.NewWriter(os.Stdout),
		backH: erases(fd) == 0x08,
	}
	t.watchResize()
	return t, nil
}
