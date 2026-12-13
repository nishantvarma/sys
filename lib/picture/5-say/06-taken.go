// taken is which cells a word may not stand on: what the picture draws
// but its words, borders, lanes' labels and lines (drawing), and the
// whole of each box in a lane, whose own words are in it.
func (f *Picture) taken() [][]bool {
	g := f.drawing()
	t := make([][]bool, len(g))
	for y, row := range g {
		t[y] = make([]bool, len(row))
		for x, r := range row {
			t[y][x] = r != ' '
		}
	}
	var fill func(b *box)
	fill = func(b *box) {
		for y := b.y; y < b.y+b.h && y < len(t); y++ {
			for x := b.x; x < b.x+b.w && x < len(t[y]); x++ {
				t[y][x] = true
			}
		}
	}
	for _, l := range f.lanes {
		for _, k := range l.kids {
			fill(k)
		}
	}
	return t
}
