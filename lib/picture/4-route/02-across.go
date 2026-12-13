// across lays the messages between a box and one beside it, straight
// from the side of one to the side of the other. The first half of them
// have their labels above, the rest below.
func across(a, b *box, ms []*arrow) {
	l, r := a, b
	if b.x < a.x {
		l, r = b, a
	}
	x0, x1 := float64(l.x+l.w)-0.5, float64(r.x)+0.5
	lo := float64(max(l.y, r.y)) + 1.5
	hi := float64(min(l.y+l.h, r.y+r.h)) - 1.5
	n := len(ms)
	for k, m := range ms {
		y := lo + (hi-lo)*float64(k+1)/float64(n+1)
		m.tail, m.head = [2]float64{x0, y}, [2]float64{x1, y}
		if m.from != l {
			m.tail, m.head = m.head, m.tail
		}
		m.said, m.anchor = [2]float64{(x0 + x1) / 2, y - 0.8}, "middle"
		if k >= (n+1)/2 {
			m.said[1] = y + 0.8
		}
	}
}
