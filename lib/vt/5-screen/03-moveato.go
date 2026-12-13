// moveato is a move to a place the program names, st's tmoveato: in
// origin mode its lines count from the scroll region's top.
func (t *Term) moveato(x, y int) {
	if t.c.state&cursororigin != 0 {
		y += t.top
	}
	t.moveto(x, y)
}
