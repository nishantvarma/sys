// visualCol is the screen column of rune index col (tty.Shown).
func visualCol(line []rune, col int) int {
	v := 0
	for _, r := range line[:min(col, len(line))] {
		_, n := tty.Shown(r, v)
		v += n
	}
	return v
}
