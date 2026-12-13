// yank is Y: a file's text goes on the clipboard, or a folder's path. y,
// the row's address, is the view's (`lib/view/7-keys/16-yank.go`).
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
