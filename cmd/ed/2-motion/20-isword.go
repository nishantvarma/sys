// isWord is whether a to c starts and ends as words do, with no letter that
// would go on beside it.
func isWord(b *buffer, a, c pos) bool {
	letter := func(p pos) bool { return classAt(b, p) == tty.Letter }
	l, r := back(b, a), fwd(b, c)
	return letter(a) && letter(c) &&
		(l == a || !letter(l)) && !letter(r)
}
