// New is a watcher on dirs, for as long as the program lives. A folder it
// cannot watch is an error that names it. A frame's program, told its window
// in $FR_WINDOW, hears nothing while its tab is out of sight (unseen), and
// the tab coming into sight is news of its own. So no one works where no
// one looks, and nothing is missed, for a program that is woken reads the
// files again, and not the news of them.
func New(dirs ...string) (*Watcher, error) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC)
	if err != nil {
		return nil, os.NewSyscallError("inotify_init1", err)
	}
	said := ""
	if win := os.Getenv("FR_WINDOW"); win != "" {
		said = state.Path("unseen", win)
		dirs = append(slices.Clip(dirs), filepath.Dir(said))
		os.MkdirAll(filepath.Dir(said), 0o755)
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
			if unseen(said) {
				continue
			}
			select {
			case on <- struct{}{}:
			default:
			}
		}
	}()
	return w, nil
}
