// yank is Y: a file's text goes on the clipboard, or a folder's path. y copies
// the row itself (copy).
func (m *fm) yank() {
	c := m.cur()
	if c == "" {
		return
	}
	abs, _ := filepath.Abs(c)
	data := []byte(abs)
	if isFile(c) {
		data, _ = os.ReadFile(c)
	}
	m.catch(m.ui.Copy(string(data)))
}
