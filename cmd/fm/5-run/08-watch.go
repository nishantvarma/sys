// watch has fm hear its folder change, so that it reads it again then or
// after a verb, and not at every key. On the terminal a change wakes the
// key read as a resize does; down a pipe the next key or wake finds the
// folder stale. With no watch, fm reads the folder at every key.
func (m *fm) watch() {
	w, err := watch.New()
	if err != nil {
		return
	}
	m.watcher = w
	m.stale.Store(true)
	go func() {
		for range w.On {
			m.stale.Store(true)
			if m.t != nil {
				m.t.Wake()
			}
		}
	}()
}
