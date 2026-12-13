// ioctl runs do on f's descriptor, as Go's poller lets it be used: f
// stays the poller's, so that a Close ends a Read under way.
func ioctl(f *os.File, do func(fd int) error) error {
	sc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var derr error
	if err := sc.Control(func(fd uintptr) {
		derr = do(int(fd))
	}); err != nil {
		return err
	}
	return derr
}
