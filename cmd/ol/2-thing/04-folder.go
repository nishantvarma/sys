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
