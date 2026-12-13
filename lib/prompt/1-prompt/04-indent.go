// indent is how many blanks a line starts with.
func indent(l string) int {
	return len(l) - len(strings.TrimLeft(l, " "+TAB))
}
