// drawn is the icon side pixels a side, each of its pixels grown square,
// so that none is blurred
func drawn(side int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, side, side))
	grown := side / len(icon)
	for y := range side {
		row := []rune(icon[y/grown])
		for x := range side {
			m.SetNRGBA(x, y, hex(inks[row[x/grown]]))
		}
	}
	return m
}
