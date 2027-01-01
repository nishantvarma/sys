// Named is the file s names in the text of the file at path: its full
// path, followed by the line s carries, as At writes one; it is empty when
// s names none. s is tried first as it stands, for what is a file already
// is no text to strip, as c has it (`sh/c:/a file is first/`); then as c reads
// a word off the screen (`sh/c:/guess is exact/`), with the punctuation around
// it stripped, and what follows its colon taken as a line only where it starts
// with a number, or is /text/, whose line c finds (`sh/c:/fn exact/`).
func Named(path, s string) string {
	if p := found(path, s); p != "" {
		return p
	}
	punct := func(but string) func(rune) bool {
		return func(r rune) bool {
			return !strings.ContainsRune(but, r) && !alnum(r)
		}
	}
	s = strings.TrimLeftFunc(s, punct("/~._"))
	s = strings.TrimRightFunc(s, punct("/~_"))
	name, rest, _ := strings.Cut(s, ":")
	line := rest[:len(rest)-len(strings.TrimLeft(rest, "0123456789"))]
	if len(rest) > 2 && rest[0] == '/' && strings.HasSuffix(rest, "/") {
		line = rest
	}
	p := found(path, name)
	if p != "" && line != "" {
		p += ":" + line
	}
	return p
}
