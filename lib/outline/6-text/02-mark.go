// mark is the length of the mark that leads a line's text, or 0 for none:
// a bullet, with a box after it or not (marked), or a row's name and the
// spaces after it (Cut).
func mark(s string) int {
	if m := marked.FindStringSubmatch(s); m != nil {
		return len(m[1])
	}
	if _, said := Cut(s); said != "" {
		return len(s) - len(said)
	}
	return 0
}
