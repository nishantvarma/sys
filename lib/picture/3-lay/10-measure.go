// measure sizes each box, its width odd so that it has a middle, and with room
// for its links, which stand along its side in the order of what they go to.
func (c *chart) measure() {
	at := c.places()
	for _, r := range c.ranks {
		for _, b := range r {
			w, h := widest(b.text)+4, len(b.text)+2
			room := 2*max(len(b.in), len(b.out)) + 1
			switch {
			case b.line():
				w, h, room = 1, 1, 1
			case b.bare:
				w, h, room = w-2, 1, 1
			}
			b.size = [2]int{h, max(w, room) | 1}
			if c.right {
				b.size = [2]int{w, max(h, room)}
			}
			slices.SortStableFunc(b.in, func(k, l *link) int {
				return at[k.up] - at[l.up]
			})
			slices.SortStableFunc(b.out, func(k, l *link) int {
				return at[k.low] - at[l.low]
			})
			side := b.size[1]
			for i, l := range b.in {
				l.arrive = side * (i + 1) / (len(b.in) + 1)
			}
			for i, l := range b.out {
				l.leave = side * (i + 1) / (len(b.out) + 1)
			}
		}
	}
}
