// turned marks each arrow that comes back to a box it was reached from, so
// that the rest go one way.
func (c *chart) turned() {
	out := map[*box][]*arrow{}
	for _, a := range c.arrows {
		out[a.from] = append(out[a.from], a)
	}
	const within, done = 1, 2
	seen := map[*box]int{}
	var walk func(b *box)
	walk = func(b *box) {
		seen[b] = within
		for _, a := range out[b] {
			a.back = seen[a.to] == within
			if seen[a.to] == 0 {
				walk(a.to)
			}
		}
		seen[b] = done
	}
	for _, b := range c.boxes {
		if seen[b] == 0 {
			walk(b)
		}
	}
}
