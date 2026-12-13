// write puts each rune of p, st's twrite, and returns how many bytes it
// took: a rune that p ends inside of waits. With shown, a control code
// goes on the screen as the caret and letter that name it.
func (t *Term) write(p []byte, shown bool) int {
	n := 0
	for n < len(p) {
		r, size := rune(p[n]), 1
		if t.mode&modeutf8 != 0 {
			if !utf8.FullRune(p[n:]) {
				break
			}
			r, size = utf8.DecodeRune(p[n:])
		}
		if shown && control(r) {
			if r&0x80 != 0 {
				r &= 0x7f
				t.put('^')
				t.put('[')
			} else if r != '\n' && r != '\r' && r != '\t' {
				r ^= 0x40
				t.put('^')
			}
		}
		t.put(r)
		n += size
	}
	return n
}
