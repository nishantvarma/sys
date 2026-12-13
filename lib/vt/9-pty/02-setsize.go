// Setsize tells the program on pty f its terminal is cols by rows, as
// st's ttyresize does, in cells alone: the pixels st gives too are the
// host's window's. The program hears SIGWINCH.
func Setsize(f *os.File, cols, rows int) error {
	return ioctl(f, func(fd int) error {
		return unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ,
			&unix.Winsize{Row: uint16(rows), Col: uint16(cols)})
	})
}
