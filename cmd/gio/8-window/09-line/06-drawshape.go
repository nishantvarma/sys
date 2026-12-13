// draw draws a cursor of shape c on the cell at r. A block is no drawing of
// its own, but the cell in other colours (line).
func (c shape) draw(gtx layout.Context, r image.Rectangle) {
	ink := hex(palette.Fore)
	switch c {
	case beam:
		r.Max.X = r.Min.X + 2
		fill(gtx, r, ink)
	case under:
		r.Min.Y = r.Max.Y - 2
		fill(gtx, r, ink)
	case hollow:
		in := r.Inset(1)
		for _, e := range []image.Rectangle{
			{r.Min, image.Pt(r.Max.X, in.Min.Y)},
			{r.Min, image.Pt(in.Min.X, r.Max.Y)},
			{image.Pt(in.Max.X, r.Min.Y), r.Max},
			{image.Pt(r.Min.X, in.Max.Y), r.Max},
		} {
			fill(gtx, e, ink)
		}
	}
}
