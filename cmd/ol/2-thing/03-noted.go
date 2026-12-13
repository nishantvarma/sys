// noted is the note ed holds unsaved at path, or in the folder at path, and
// its text from the window's text file (`cmd/ed/7-loop/14-share.go`), so that
// the lens shows what is typed, not what was saved.
func (l *lensing) noted(path string) (string, []byte, bool) {
	note := state.Read(l.unsavedf)
	if note != path && !strings.HasPrefix(note, filepath.Clean(path)+"/") {
		return "", nil, false
	}
	b, err := os.ReadFile(l.textf)
	return note, b, err == nil
}
