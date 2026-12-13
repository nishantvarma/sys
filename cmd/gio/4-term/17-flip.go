// flip is colour x, c in red, green and blue, as a reversed screen shows it:
// own, one of the terminal's own two, becomes the other, and any other colour
// is inverted, as in st.
func flip(x, own, other vt.Color, c [3]uint8) [3]uint8 {
	if x == own {
		return rgb(other)
	}
	return [3]uint8{^c[0], ^c[1], ^c[2]}
}
