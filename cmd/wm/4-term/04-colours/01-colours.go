// colours is a cell's foreground and background as st's xdrawglyph makes them.
// Bold brightens the first eight colours. A reversed screen, rev, inverts each
// colour and swaps the terminal's own two (flip). Faint goes halfway to the
// ground, where st halves the colour toward black, so it fades on a light
// ground too.
func colours(c vt.Cell, rev bool) (fg, bg string) {
	f, b := c.Fg, c.Bg
	if c.Attr&(vt.Bold|vt.Faint) == vt.Bold && f <= 7 {
		f += 8
	}
	fc, bc := rgb(f), rgb(b)
	if rev {
		fc = flip(f, vt.Fore, vt.Back, fc)
		bc = flip(b, vt.Back, vt.Fore, bc)
	}
	if c.Attr&(vt.Bold|vt.Faint) == vt.Faint {
		for i := range fc {
			fc[i] = uint8((int(fc[i]) + int(bc[i])) / 2)
		}
	}
	if c.Attr&vt.Reverse != 0 {
		fc, bc = bc, fc
	}
	if c.Attr&vt.Invisible != 0 {
		fc = bc
	}
	return code(fc), code(bc)
}
