// column is the column where rune i of a line shows.
func column(line []rune, i int) int {
	col := 0
	for _, c := range line[:min(i, len(line))] {
		col += widthAt(c, col)
	}
	return col
}
