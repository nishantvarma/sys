// Shape is the cursor's shape as the program asked for it, DECSCUSR's 0
// to 7: up to 2 a block, 3 and 4 an underline, 5 and 6 a bar, 7 st's
// snowman; 0 is also the host's own.
func (t *Term) Shape() int {
	return t.shape
}
