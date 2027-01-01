// New has wake called as a file changes in dirs, for as long as the program
// lives, and makes those not there yet. A folder it cannot watch is an error
// that names it. A program of a desk, told its window in $FR_WINDOW, watches
// the folder that says who is out of sight too (unseen), so that its own
// coming into sight is news.
func New(wake func(), dirs ...string) (*Watcher, error) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC)
	if err != nil {
		return nil, os.NewSyscallError("inotify_init1", err)
	}
	said := ""
	if win := os.Getenv("FR_WINDOW"); win != "" {
		said = state.Path("unseen", win)
		dirs = append(slices.Clip(dirs), filepath.Dir(said))
	}
	w := &Watcher{fd: fd, fixed: map[int]bool{}}
	for _, d := range dirs {
		os.MkdirAll(d, 0o755)
		wd, err := unix.InotifyAddWatch(fd, d, mask)
		if err != nil {
			unix.Close(fd)
			return nil, fmt.Errorf("watch %s: %w", d, err)
		}
		w.fixed[wd] = true
	}
	go hear(fd, said, wake)
	return w, nil
}
