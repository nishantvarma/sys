// line draws strip k with its corner at at, one rune per column.
func (v *window) line(on *image.RGBA, k *strip, at image.Point) {
	for _, r := range k.runs {
		fg, bg := hex(r.fg), hex(cmp.Or(r.bg, palette.Back))
		if r.cur == block {
			fg, bg = hex(palette.Back), hex(palette.Fore)
		}
		end := at.X + utf8.RuneCountInString(r.text)*v.text.cell
		cells := image.Rect(at.X, at.Y, end, at.Y+cellH)
		v.text.print(on.SubImage(cells).(*image.RGBA), r.text, fg, bg,
			r.bold)
		cells.Max.X = at.X + v.text.cell
		r.cur.draw(on, cells)
		if r.underline {
			fill(on, image.Rect(at.X, at.Y+cellH-2, end,
				at.Y+cellH-1), hex(r.fg))
		}
		at.X = end
	}
}
