// held is the texts that eds hold unsaved, by file, of the file at path or of
// those in the folder at path (`cmd/ed/7-loop/14-share.go`), so that the lens
// shows what is typed, not what was saved.
func (l *lensing) held(path string) map[string][]byte {
	held, in := map[string][]byte{}, filepath.Clean(path)+"/"
	for _, f := range state.Unsaved(l.win) {
		if f != path && !strings.HasPrefix(f, in) {
			continue
		}
		b, err := os.ReadFile(state.Text(l.win, f))
		if err == nil {
			held[f] = b
		}
	}
	return held
}
