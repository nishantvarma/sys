// Mark is the length of the mark that leads a line's text, or 0 for none:
// a bullet, with a box after it or not (Marked), or a row's name and the
// spaces after it (Cut).
func Mark(s string) int {
	if m := Marked.FindStringSubmatch(s); m != nil {
		return len(m[1])
	}
	if _, said := Cut(s); said != "" {
		return len(s) - len(said)
	}
	return 0
}
