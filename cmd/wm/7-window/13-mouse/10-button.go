// button is a button as st numbers them: 1 left, 2 middle, 3 right, 4 and 5
// the wheel up and down, 0 none.
func button(b int) int { return bits.Len(uint(b)) }
