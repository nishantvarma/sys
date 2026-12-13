func quoted(line []rune, i int) string {
	if i < 0 || i >= len(line) {
		return ""
	}
	before, after := string(line[:i]), string(line[i:])
	a, z := strings.LastIndex(before, "`"), strings.Index(after, "`")
	if strings.Count(before, "`")%2 == 0 || z < 0 {
		return ""
	}
	return before[a+1:] + after[:z]
}
