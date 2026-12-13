// box draws a box, its border and its words in the middle; a line passing a
// rank is its links' to draw.
func (p *page) box(b *box) {
	if b.line() {
		return
	}
	z := [2]int{b.at[0] + b.size[0] - 1, b.at[1] + b.size[1] - 1}
	from, to := p.cell(b.at[0], b.at[1]), p.cell(z[0], z[1])
	if !b.bare {
		for _, turn := range [][2]int{{from[0], to[1]},
			{to[0], from[1]}} {
			p.line(from, turn)
			p.line(turn, to)
		}
	}
	y := from[1] + (to[1]-from[1]+1-len(b.text))/2
	for i, t := range b.text {
		said := []rune(t)
		x := from[0] + (to[0]-from[0]+1-len(said))/2
		for j, r := range said {
			p.runes[[2]int{x + j, y + i}] = r
		}
	}
}
