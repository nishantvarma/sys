func fill(on *image.RGBA, r image.Rectangle, c color.NRGBA) {
	draw.Draw(on, r, image.NewUniform(c), image.Point{}, draw.Src)
}
