// runes draws b and what it holds: its border, then its label and note
// centred, or, when it holds boxes, its title and its boxes. A bar, a
// lane alone, has its note in it and its label at the left.
func (b *box) runes(g cells, depth int) {
	g.border(b.x, b.y, b.w, b.h)
	row := b.y + 1
	if len(b.kids) == 0 {
		mid := float64(b.x) + float64(b.w)/2
		if depth > 0 {
			g.centre(mid, row, b.label)
			row++
		}
		for i, t := range b.lines {
			g.centre(mid, row+i, t)
		}
		return
	}
	g.write(b.x+2, row, b.title())
	for _, k := range b.kids {
		k.runes(g, depth+1)
	}
}
