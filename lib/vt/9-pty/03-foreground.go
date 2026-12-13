// Foreground is the process group in the foreground of pty f, as tmux
// asks which program runs in a pane: the shell's own while it waits at
// its prompt, else the command it runs.
func Foreground(f *os.File) (int, error) {
	var g int
	err := ioctl(f, func(fd int) (err error) {
		g, err = unix.IoctlGetInt(fd, unix.TIOCGPGRP)
		return err
	})
	return g, err
}
