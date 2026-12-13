// nameOf is what an address is called: its last element where it is a
// place, the word whole where it is none, a commit or a url.
func nameOf(at string) string {
	if filepath.IsAbs(at) {
		return filepath.Base(at)
	}
	return at
}
