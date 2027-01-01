func hex(c string) color.NRGBA {
	p := parts(c)
	return color.NRGBA{R: p[0], G: p[1], B: p[2], A: 255}
}
