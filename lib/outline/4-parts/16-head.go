// head is how high a line of markdown's #s heads what follows, from 1 for
// #, and 0 for a line that is none.
func head(text string) int {
	n := len(text) - len(strings.TrimLeft(text, "#"))
	if n == 0 || n > 6 || !strings.HasPrefix(text[n:], " ") {
		return 0
	}
	return n
}
