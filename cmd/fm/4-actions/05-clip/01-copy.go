// copy is y: the rows go in the clip, for p to put, and their addresses on the
// clipboard.
func (m *fm) copy() {
	m.clip, m.cutting, m.sel = m.targets(), false, map[string]bool{}
	m.catch(m.ui.Copy(tty.Clipboard, strings.Join(m.clip, NL)))
}
