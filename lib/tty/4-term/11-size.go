// Size is the terminal's width and height in cells, 80 by 24 when it
// cannot say.
func (t *Term) Size() (int, int) {
	w, h, err := term.GetSize(t.fd)
	if err != nil || w == 0 || h == 0 {
		return 80, 24
	}
	return w, h
}
