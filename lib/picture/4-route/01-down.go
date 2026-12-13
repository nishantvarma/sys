// down lays the messages between a box and one below it, from the side of
// one that faces the other to the side that faces back: straight down
// where the two overlap, slanted between their near ends where they do
// not. The first half of them have their labels at their left, the rest
// at their right, so the labels of two that pass each other stand apart.
func down(a, b *box, ms []*arrow) {
	up, low := a, b
	if b.y < a.y {
		up, low = b, a
	}
	y0, y1 := float64(up.y+up.h)-0.5, float64(low.y)+0.5
	lo := float64(max(up.x, low.x)) + 1.5
	hi := float64(min(up.x+up.w, low.x+low.w)) - 1.5
	n := len(ms)
	for k, m := range ms {
		x0 := lo + (hi-lo)*float64(k+1)/float64(n+1)
		x1 := x0
		if hi < lo { // they do not overlap
			in, out := 2*float64(k), 2*float64(n-1-k)
			if up.x < low.x {
				x0 = float64(up.x+up.w) - 1.5 - out
				x1 = float64(low.x) + 1.5 + in
			} else {
				x0 = float64(up.x) + 1.5 + in
				x1 = float64(low.x+low.w) - 1.5 - out
			}
		}
		m.tail, m.head = [2]float64{x0, y0}, [2]float64{x1, y1}
		if m.from != up {
			m.tail, m.head = m.head, m.tail
		}
		mx, my := (x0+x1)/2, (y0+y1)/2
		if k < n/2 {
			m.said, m.anchor = [2]float64{mx - 1, my}, "end"
		} else {
			m.said, m.anchor = [2]float64{mx + 1, my}, "start"
		}
	}
}
