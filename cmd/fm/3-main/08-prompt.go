func (m *fm) prompt(msg, def string) (string, bool) {
	return m.ui.Ask(msg, def)
}
