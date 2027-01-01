// Window is the number of a window that a text is, 0x2c00007, or 0. So the
// line of one that no line started says which it is (Come), and starts none.
func Window(text string) int {
	if !strings.HasPrefix(text, "0x") {
		return 0
	}
	n, _ := strconv.ParseInt(text, 0, 64)
	return int(n)
}
