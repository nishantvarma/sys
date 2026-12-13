func target(line []rune, i int) string {
	if i < 0 || i >= len(line) {
		return ""
	}
	s, at := string(line), len(string(line[:i]))
	for _, m := range link.FindAllStringSubmatchIndex(s, -1) {
		if m[4] >= 0 && m[0] <= at && at < m[1] {
			return s[m[4]:m[5]]
		}
	}
	return ""
}
