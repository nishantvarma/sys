func (m *fm) help() {
	keys := view.Keys("folder")
	for _, b := range bindings() {
		keys = append(keys, [2]string{b.key, b.desc})
	}
	if m.t == nil {
		outline.Help(m.ui, "Shortcuts", keys)
		return
	}
	tty.Help(m.t, "Shortcuts", keys)
}
