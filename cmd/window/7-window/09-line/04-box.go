// box fills r, its corners round, of radius n, and smoothed.
func box(on *image.RGBA, r image.Rectangle, n int, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			// how far past a corner's middle, each way
			past := image.Pt(max(r.Min.X+n-1-x, x-r.Max.X+n, 0),
				max(r.Min.Y+n-1-y, y-r.Max.Y+n, 0))
			off := math.Hypot(float64(past.X), float64(past.Y))
			in := max(0, min(1, float64(n)+0.5-off))
			at, ink := on.RGBAAt(x, y), uint8(255*in)
			on.SetRGBA(x, y, color.RGBA{
				blend(at.R, c.R, at.R, ink),
				blend(at.G, c.G, at.G, ink),
				blend(at.B, c.B, at.B, ink), 255})
		}
	}
}
