// shift moves the picture d cells right: every box, and every message's
// line and word. The lanes' labels stay in the column at left.
func (f *Picture) shift(d int) {
	var move func(b *box)
	move = func(b *box) {
		b.x += d
		for _, k := range b.kids {
			move(k)
		}
	}
	for _, l := range f.lanes {
		move(l)
	}
	for _, m := range f.arrows {
		m.tail[0] += float64(d)
		m.head[0] += float64(d)
		m.said[0] += float64(d)
	}
	f.left += d
	f.w += d
}
