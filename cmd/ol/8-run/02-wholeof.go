// wholeOf is thing as cur would hold it: a place by its whole path, one not
// there too, or, for a word that is no file here, the address c has for it, as
// for a commit, a url or a pronoun.
func wholeOf(thing string) (string, error) {
	path, _ := outline.Address(thing)
	if _, err := os.Lstat(path); err != nil {
		if at := addressed(thing); at != "" {
			return at, nil
		}
	}
	return filepath.Abs(thing)
}
