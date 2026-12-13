func grid(w, h int) cells {
	g := make(cells, h)
	for i := range g {
		g[i] = []rune(strings.Repeat(" ", w))
	}
	return g
}
