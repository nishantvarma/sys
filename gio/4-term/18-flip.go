// flip is colour x, c in red, green and blue, as the screen reversed
// shows it: the terminal's own, own, the other of its two, and any other
// its every part inverted, as st inverts it
func flip(x, own, other vt.Color, c [3]uint8) [3]uint8 {
	if x == own {
		return rgb(other)
	}
	return [3]uint8{^c[0], ^c[1], ^c[2]}
}
