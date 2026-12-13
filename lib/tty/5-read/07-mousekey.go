// mouseKey is a mouse report as a key, at a cell counted from 1.
func mouseKey(button, x, y int, up bool) Key {
	name := KMouse
	if up {
		name = KMouseUp
	}
	return Key{Name: name, X: x, Y: y, Button: button}
}
