// box draws a line a pixel wide, inside of r and along it.
func box(on *image.RGBA, r image.Rectangle, c color.NRGBA) {
	in := r.Inset(1)
	for _, side := range []image.Rectangle{
		{r.Min, image.Pt(r.Max.X, in.Min.Y)},
		{r.Min, image.Pt(in.Min.X, r.Max.Y)},
		{image.Pt(in.Max.X, r.Min.Y), r.Max},
		{image.Pt(r.Min.X, in.Max.Y), r.Max},
	} {
		fill(on, side, c)
	}
}
