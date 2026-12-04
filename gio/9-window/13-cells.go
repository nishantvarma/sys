// cells is how many columns and rows of text fit in area, one of each
// at the least, and how wide and how high each is
func (v *window) cells(gtx layout.Context, area image.Rectangle) (cols,
	rows, cw, h int) {
	cw, h = v.text.cell, gtx.Dp(unit.Dp(v.text.high))
	return max(1, area.Dx()/cw), max(1, area.Dy()/h), cw, h
}
