// watch wakes fm as what it shows changes: cur, where it follows it, what is
// chosen, and the folder it is in, which it then reads again, as after a verb,
// and not at every key. With no watch it reads the folder at every key.
func (m *fm) watch() {
	dirs := []string{filepath.Dir(m.path("these"))}
	if m.follows {
		dirs = append(dirs, filepath.Dir(m.path("cur")))
	}
	watch.New(m.ui.Wake, dirs...)
	m.watcher, _ = watch.New(func() {
		m.stale.Store(true)
		m.ui.Wake()
	})
	m.stale.Store(true)
}
