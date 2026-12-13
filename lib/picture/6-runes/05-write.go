func (g cells) write(x, y int, s string) {
	for i, r := range []rune(s) {
		g.put(x+i, y, r)
	}
}
