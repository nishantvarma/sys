// paste is p: it copies here what y holds, or moves here what x holds, so x
// and p in one folder rename. What moved is held no more.
func (m *fm) paste() {
	switch {
	case !m.cutting:
		for _, src := range m.clip {
			m.put(src, "cp", "-aT", src)
		}
	case !m.held(m.clip...):
		m.clip = slices.DeleteFunc(m.clip, func(src string) bool {
			return m.put(src, "mv", "-nT", src)
		})
	}
}
