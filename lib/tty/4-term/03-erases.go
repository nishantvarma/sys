// erases is the byte the terminal at fd sends for backspace, its erase as
// stty says it: ^? on most, ^H on a few. A terminal sends the other of the
// two for ctrl and backspace, as st and xterm do; tmux passes both on.
func erases(fd int) byte {
	tio, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return 0x7f
	}
	return tio.Cc[unix.VERASE]
}
