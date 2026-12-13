// line draws strip k with its corner at at, one rune per column.
func (v *window) line(gtx layout.Context, k *strip, at image.Point) {
	x, h, cw := 0, gtx.Dp(unit.Dp(v.text.high)), v.text.cell
	for _, r := range k.runs {
		n := len([]rune(r.text))
		left, right := at.X+x*cw, at.X+(x+n)*cw
		bg := hex(palette.Back)
		if r.bg != "" {
			bg = hex(r.bg)
		}
		v.label(gtx, left, at.Y, r.text, hex(r.fg), bg, r.bold)
		if r.underline {
			fill(
				gtx,
				image.Rect(left, at.Y+h-2, right, at.Y+h-1),
				hex(r.fg),
			)
		}
		if r.beam {
			beam(gtx, image.Pt(left, at.Y), h)
		}
		x += n
	}
}
