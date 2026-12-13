// Rgb is the colour's red, green and blue: its own, or, from 16 to 255,
// xterm's, a cube of 6 by 6 by 6 and 24 greys, which st loads too. The
// first 16 and the terminal's own are the host's to pick: ok is false.
func (c Color) Rgb() (r, g, b uint8, ok bool) {
	switch {
	case c&truecolor != 0:
		return uint8(c >> 16), uint8(c >> 8), uint8(c), true
	case c < 16 || c > 255:
		return 0, 0, 0, false
	case c < 232:
		i := c - 16
		return sixd(i / 36 % 6), sixd(i / 6 % 6), sixd(i % 6), true
	}
	v := uint8(0x08 + 0x0a*(c-232))
	return v, v, v, true
}
