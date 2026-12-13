// alnum is whether r is an ASCII letter or digit, what c keeps at either
// end of a word.
func alnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		r >= '0' && r <= '9'
}
