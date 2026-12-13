// Follow watches dirs as well, in place of the folders it followed last.
// fm follows the folder it is in and those open under it, and the lens
// every folder of a folder it reads whole. A folder it cannot watch goes
// unfollowed, and a save there goes unheard. A fixed folder is watched
// already, by whatever name, and following it never lets its watch go;
// nor does following a folder by two names, which inotify watches once.
func (w *Watcher) Follow(dirs ...string) {
	if slices.Equal(dirs, w.dirs) {
		return
	}
	now := map[int]bool{}
	for _, d := range dirs {
		wd, err := unix.InotifyAddWatch(w.fd, d, mask)
		if err == nil && !w.fixed[wd] {
			now[wd] = true
		}
	}
	for wd := range w.follows {
		if !now[wd] {
			unix.InotifyRmWatch(w.fd, uint32(wd))
		}
	}
	w.dirs, w.follows = slices.Clone(dirs), now
}
