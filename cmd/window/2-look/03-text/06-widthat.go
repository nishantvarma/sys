// widthAt is how many columns rune c of a text takes from column col
// (tty.Shown): one at least, for a strip holds a rune a column.
func widthAt(c rune, col int) int {
	_, n := tty.Shown(c, col)
	return max(1, n)
}
