func row(l line) (name, said string, col int) {
	name, said = outline.Cut(l.text)
	return name, said, l.in +
		utf8.RuneCountInString(l.text[:len(l.text)-len(said)])
}
