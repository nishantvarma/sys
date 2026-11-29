// noted is the note ed holds unsaved at path, or in the folder at path,
// and the text it holds of it: what the window's text file holds, for the
// window's unsaved file names that note (`ed/7-loop/14-share.go`). So the
// lens shows what is typed, not what was last saved; false when ed holds
// none there.
func (l *lensing) noted(path string) (string, []byte, bool) {
	note := state.Read(l.unsavedf)
	if note != path && !strings.HasPrefix(note, filepath.Clean(path)+"/") {
		return "", nil, false
	}
	b, err := os.ReadFile(l.textf)
	return note, b, err == nil
}
