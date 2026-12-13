// Untab is a line with spaces for its tabs, each up to the next multiple of 8.
func Untab(line string) string {
	if !strings.Contains(line, TAB) {
		return line
	}
	var b strings.Builder
	col := 0
	for _, r := range line {
		if r == '\t' {
			b.WriteString(strings.Repeat(" ", 8-col%8))
			col += 8 - col%8
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}
