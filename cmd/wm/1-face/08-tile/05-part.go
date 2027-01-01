// part is e in b's pixels. Parts that share an edge share its pixel, so ▀
// and ▄ meet and never overlap.
func (b *bitmap) part(e eighths) image.Rectangle {
	x := func(n int) int { return (n*b.wide + 4) / 8 }
	y := func(n int) int { return (n*b.high + 4) / 8 }
	return image.Rect(x(e[0]), y(e[1]), x(e[2]), y(e[3]))
}
