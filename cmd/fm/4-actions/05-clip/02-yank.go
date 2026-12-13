// yank is Y: a file's text goes on the clipboard, or a folder's path. y copies
// the row itself (copy).
func (m *fm) yank() {
	text := m.cur()
	if isFile(text) {
		b, err := os.ReadFile(text)
		if !m.catch(err) {
			return
		}
		text = string(b)
	}
	m.catch(m.ui.Copy(tty.Clipboard, text))
}
