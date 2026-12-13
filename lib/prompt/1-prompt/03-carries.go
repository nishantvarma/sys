// carries is whether a line carries on the block above it, though it is
// indented no more than its first line.
func carries(l string) bool {
	l = strings.TrimSpace(l)
	word, _, _ := strings.Cut(l, " ")
	word = strings.TrimRight(word, ":")
	return strings.ContainsAny(l[:1], ")]}") || slices.Contains(
		[]string{"elif", "else", "except", "finally"}, word)
}
