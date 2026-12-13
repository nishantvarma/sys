// esc returns where the escape sequence at s[i] ends, or i if none starts
// there.
func esc(s string, i int) int {
	if s[i] != 0x1b {
		return i
	}
	j := i + 1
	if j < len(s) && s[j] == '[' {
		j++
		for j < len(s) && !csiFinal(s[j]) {
			j++
		}
	}
	return min(j+1, len(s))
}
