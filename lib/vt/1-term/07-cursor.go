// cursor is st's TCursor; its attr.Rune is unused.
type cursor struct {
	attr  Cell
	x, y  int
	state cstate
}
