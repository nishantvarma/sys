// visualCol is the screen column of rune index col, counting tab stops and
// a wide rune's two columns.
func visualCol(line []rune, col int) int {
	v := 0
	for i := 0; i < col && i < len(line); i++ {
		if line[i] == '\t' {
			v += tabWidth - v%tabWidth
		} else {
			v += max(1, tty.Width(string(line[i])))
		}
	}
	return v
}
