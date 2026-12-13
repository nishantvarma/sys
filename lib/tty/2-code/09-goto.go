// Goto moves the cursor to row and col, counted from 1.
func Goto(row, col int) string {
	return "\x1b[" + strconv.Itoa(row) + ";" + strconv.Itoa(col) + "H"
}
