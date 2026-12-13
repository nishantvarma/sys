func (m *fm) help() {
	keys := view.Keys("dir")
	for _, b := range m.order {
		keys = append(keys, [2]string{b.key, b.desc})
	}
	if m.t == nil {
		outline.Help(m.ui, "Shortcuts", keys)
		return
	}
	tty.Help(m.t, "Shortcuts", keys)
}
