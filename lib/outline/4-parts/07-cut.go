// Cut parts a row's text at its first run of two spaces or more into its
// name and what is said of it; said is "" when the text is no row. Text
// and Parts read a row with it, and sys/picture reads a box.
func Cut(text string) (name, said string) {
	i := strings.Index(text, "  ")
	if i <= 0 {
		return "", ""
	}
	return text[:i], strings.TrimLeft(text[i:], " ")
}
