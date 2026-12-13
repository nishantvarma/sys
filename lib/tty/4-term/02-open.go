// Open is the terminal for a program that fills it: stdin raw, the screen the
// program's (take), and each of modes on. Suspend lends it to a child, and
// Close undoes it all.
func Open(modes ...Mode) (*Term, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	t := &Term{
		fd:    fd,
		state: state,
		out:   bufio.NewWriter(os.Stdout),
		modes: modes,
		backH: erases(fd) == 0x08,
	}
	t.watchResize()
	t.take()
	return t, nil
}
