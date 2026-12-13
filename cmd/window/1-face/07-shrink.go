// shrink is a colour glyph of from pixels, premultiplied BGRA as freetype
// gives it, its rows pitch bytes apart, made to pixels, no larger than from:
// each pixel is the average of those that fall in it.
func shrink(bgra []uint8, pitch int, from, to image.Point) *image.RGBA {
	img := image.NewRGBA(image.Rectangle{Max: to})
	sum, n := make([]int, len(img.Pix)), make([]int, to.X*to.Y)
	for y := range from.Y {
		for x := range from.X {
			i := y*to.Y/from.Y*to.X + x*to.X/from.X
			p := bgra[pitch*y+4*x:]
			// BGRA to RGBA
			for c, part := range [4]int{2, 1, 0, 3} {
				sum[4*i+c] += int(p[part])
			}
			n[i]++
		}
	}
	for i := range img.Pix {
		img.Pix[i] = uint8(sum[i] / n[i/4])
	}
	return img
}
