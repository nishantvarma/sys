// path is where this window's state of a kind is kept.
func (m *fm) path(kind string) string { return state.Path(kind, m.win) }
