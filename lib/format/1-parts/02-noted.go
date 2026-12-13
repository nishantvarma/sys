// Noted is whether a file is a note, which a person writes and Parts reads
// by its marks: a markdown file, or a file with no extension that is no
// script. Any other file is a program, whose prose is its comments. The
// check tells prose the same way (`sh/check:/a leaf, a name with no/`).
func Noted(name string, text []byte) bool {
	switch filepath.Ext(name) {
	case "":
		return !bytes.HasPrefix(text, []byte("#!"))
	case ".md":
		return true
	}
	return false
}
