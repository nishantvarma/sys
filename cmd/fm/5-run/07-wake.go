// wake has fm on the terminal hear these change while it waits on a key, and
// cur when it follows it: their folders wake the read as a resize does
// (watch.Wake). Down a pipe the host wakes it with a size.
func (m *fm) wake() {
	if m.t == nil {
		return
	}
	if m.follows {
		watch.Wake(filepath.Dir(m.this), m.t.Wake)
	}
	watch.Wake(filepath.Dir(m.path("these")), m.t.Wake)
}
