// openLine puts a blank line under row, and returns its start.
func (b *buffer) openLine(row int) pos {
	b.replace(row+1, row+1, [][]rune{{}})
	return pos{row + 1, 0}
}
