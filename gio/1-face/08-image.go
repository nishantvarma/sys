// image is txt in fg on bg, high pixels tall, a rune a column
func (t *typeface) image(
	txt string,
	fg, bg color.NRGBA,
	bold bool,
	high int,
) *image.RGBA {
	runes := []rune(txt)
	img := image.NewRGBA(image.Rect(0, 0, max(1, len(runes)*t.cell), high))
	for i := 0; i < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		p[0], p[1], p[2], p[3] = bg.R, bg.G, bg.B, 255
	}
	weight := 0
	if bold {
		weight = 1
	}
	to := [3]uint8{fg.R, fg.G, fg.B}
	from := [3]uint8{bg.R, bg.G, bg.B}
	base := t.ascent + 1
	for i, r := range runes {
		g := t.glyph(r, weight)
		stamp(img, g, image.Pt(i*t.cell+g.left, base-g.top), to, from)
	}
	return img
}
