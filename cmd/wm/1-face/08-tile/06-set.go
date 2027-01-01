// set makes the ink in r, all three parts of each pixel, ink of 255.
func (b *bitmap) set(r image.Rectangle, ink uint8) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := 3 * r.Min.X; x < 3*r.Max.X; x++ {
			b.cover[3*b.wide*y+x] = ink
		}
	}
}
