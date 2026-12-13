// Start runs cmd on a new pty cols by rows, as st's ttynew does: in a
// session of its own, the pty its controlling terminal and its input,
// output and error, but for those cmd has set already: a host's program
// keeps the pipe it speaks on and has the pty for its error alone, where
// what it runs finds its terminal, /dev/tty. The file returned is the
// pty's other end: what cmd writes there is read from it, and what is
// written to it cmd reads. The pty is Linux's, /dev/ptmx and its ioctls,
// where st's openpty is the C library's.
//
// cmd's environment loses COLUMNS, LINES and TERMCAP, which would size
// the terminal otherwise, and its TERM is st's, as st's execsh has it.
// Unlike execsh, Start does not set LOGNAME, USER, SHELL and HOME, which
// the host's environment has already, and does not restore the signals
// st took: a signal the host ignores stays ignored, for Go cannot undo it
// between the fork and the exec.
func Start(cmd *exec.Cmd, cols, rows int) (*os.File, error) {
	ptm, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	var n uint32
	err = ioctl(ptm, func(fd int) error {
		if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK,
			0); err != nil {
			return err
		}
		n, err = unix.IoctlGetUint32(fd, unix.TIOCGPTN)
		return err
	})
	if err == nil {
		err = Setsize(ptm, cols, rows)
	}
	var pts *os.File
	if err == nil {
		pts, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n),
			os.O_RDWR|syscall.O_NOCTTY, 0)
	}
	if err != nil {
		ptm.Close()
		return nil, err
	}
	defer pts.Close()
	// the pty stands in for each of the three cmd leaves unset, and is
	// its controlling terminal through the first
	unset := []bool{cmd.Stdin == nil, cmd.Stdout == nil, cmd.Stderr == nil}
	ctty := slices.Index(unset, true)
	if ctty < 0 {
		ptm.Close()
		return nil, errors.New("vt: cmd leaves the pty no descriptor")
	}
	if unset[0] {
		cmd.Stdin = pts
	}
	if unset[1] {
		cmd.Stdout = pts
	}
	if unset[2] {
		cmd.Stderr = pts
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true,
		Ctty: ctty}
	cmd.Env = environ(cmd.Environ())
	if err := cmd.Start(); err != nil {
		ptm.Close()
		return nil, err
	}
	return ptm, nil
}
