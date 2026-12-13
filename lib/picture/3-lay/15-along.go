// along places the ranks one after another, each as deep as its deepest box,
// with room between for the rows where links turn, and before a head or a word
// for a straight piece.
func (c *chart) along() {
	at, step, straight := 0, 1, 0
	if c.right { // a cell is half as wide as it is high
		step, straight = 2, 1
	}
	for _, r := range c.ranks {
		deep := 0
		var ls []*link
		for _, b := range r {
			deep = max(deep, b.size[0])
			ls = append(ls, b.out...)
		}
		for _, b := range r {
			if b.line() {
				b.size[0] = deep
			}
			b.at[0] = at + (deep-b.size[0])/2
		}
		rows, before, after := turns(ls), straight, straight
		between := 0
		if rows > 0 {
			between = (rows-1)*step + 1
		}
		for _, l := range ls {
			if rows > 0 && (l.upHead || l.up.word()) {
				before = straight + 1
			}
			if rows == 0 || l.lowHead || l.low.word() {
				after = straight + 1
			}
		}
		for _, l := range ls {
			l.turn = at + deep + before + l.turn*step
		}
		at += deep + before + between + after
	}
}
