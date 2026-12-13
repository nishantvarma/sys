// wake lets ed hear cur change while it waits for a key: a change in cur's
// folder wakes the read as a resize does (watch.Wake). Down a pipe the
// host wakes ed with a size, as gio's window does
// (`cmd/gio/5-host/08-handle/01-handle.go:/a size wakes a program/`).
func (e *editor) wake() {
	if e.curf != "" && e.t != nil {
		watch.Wake(filepath.Dir(e.curf), e.t.Wake)
	}
}
