// Hidden is whether the program hid the cursor, DECTCEM.
func (t *Term) Hidden() bool {
	return t.mode&modehide != 0
}
