// word is whether s is safe in a tmux format and on a command line:
// letters, digits, - and _.
func word(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) &&
			r != '-' && r != '_'
	})
}
