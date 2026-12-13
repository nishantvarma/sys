// Note is the note an address names, as ed -f edits it: a file, from its
// line, or a folder's README from its top. It is nothing for a folder with
// no README, a file gone, or a file that is no note (File).
func Note(at string) (string, int, bool) {
	path, line := Address(at)
	fi, err := os.Stat(path)
	if err != nil {
		return "", 0, false
	}
	if fi.IsDir() {
		notes := []string{"README.md", "README", "readme.md"}
		for _, r := range notes {
			p := filepath.Join(path, r)
			if _, err := File(p); err == nil {
				return p, 0, true
			}
		}
		return "", 0, false
	}
	_, err = File(path)
	return path, line, err == nil
}
