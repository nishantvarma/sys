// carries is whether a line carries on the block above it, though it is
// indented no more than its first line.
func carries(l string) bool {
	l = strings.TrimSpace(l)
	word := strings.TrimRight(strings.SplitN(l, " ", 2)[0], ":")
	return strings.ContainsAny(l[:1], ")]}") || slices.Contains(
		[]string{"elif", "else", "except", "finally"}, word)
}
