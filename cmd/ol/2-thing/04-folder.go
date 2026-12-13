// folder is a path where it is a folder, else the folder it is in; a word
// that is no place is held where ol is.
func folder(path string) string {
	if !filepath.IsAbs(path) {
		return "."
	}
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
		return filepath.Dir(path)
	}
	return path
}

// nameOf is what an address is called: its last element where it is a
// place, the word whole where it is none, a commit or a url.
func nameOf(at string) string {
	if filepath.IsAbs(at) {
		return filepath.Base(at)
	}
	return at
}
