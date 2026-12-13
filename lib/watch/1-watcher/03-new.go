// New is a watcher on dirs, for as long as the program lives. A folder it
// cannot watch is an error that names it.
func New(dirs ...string) (*Watcher, error) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC)
	if err != nil {
		return nil, os.NewSyscallError("inotify_init1", err)
	}
	on := make(chan struct{}, 1)
	w := &Watcher{On: on, fd: fd, fixed: map[int]bool{}}
	for _, d := range dirs {
		wd, err := unix.InotifyAddWatch(fd, d, mask)
		if err != nil {
			unix.Close(fd)
			return nil, fmt.Errorf("watch %s: %w", d, err)
		}
		w.fixed[wd] = true
	}
	go func() {
		buf := make([]byte, 4096)
		for {
			if n, err := unix.Read(fd, buf); err != nil || n <= 0 {
				return
			}
			select {
			case on <- struct{}{}:
			default:
			}
		}
	}()
	return w, nil
}
