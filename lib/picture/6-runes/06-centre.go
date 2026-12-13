func (g cells) centre(mid float64, y int, s string) {
	g.write(int(math.Round(mid-float64(runes(s))/2)), y, s)
}
