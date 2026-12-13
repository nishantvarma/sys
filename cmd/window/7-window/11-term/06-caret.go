// caret is the cursor a program asks for by n, DECSCUSR's, and whether it
// blinks. 0, what it is before one asks, is ours to choose.
func caret(n int) (c shape, blinks bool) {
	switch n {
	case 0, 5:
		return beam, true
	case 6:
		return beam, false
	case 3, 4:
		return under, n == 3
	}
	return block, n == 1
}
