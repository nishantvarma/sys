// ways gives each arrow key's direction, for the eye to go after ` (toward).
var ways = map[string]image.Point{
	tty.KLeft: {-1, 0}, tty.KRight: {1, 0},
	tty.KUp: {0, -1}, tty.KDown: {0, 1},
}
