// spaces is how many spaces ln starts with.
func spaces(ln []rune) int {
	n := 0
	for n < len(ln) && ln[n] == ' ' {
		n++
	}
	return n
}
