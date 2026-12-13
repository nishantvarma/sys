// A Cell is a place on the screen: the rune a program wrote there, and
// how it is drawn.
type Cell struct {
	Rune   rune
	Attr   Attr
	Fg, Bg Color
}
