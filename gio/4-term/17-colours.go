// colours is a cell's foreground and background as st's xdrawglyph
// makes them: bold brightens the first eight; the screen reversed inverts
// a colour, and trades the terminal's own two; faint goes halfway to its
// ground, where st halves it toward black, so that it fades on a light
// ground too; a cell reversed trades the two; and an invisible one hides
// its rune.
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
