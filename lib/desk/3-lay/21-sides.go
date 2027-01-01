// sides are the edges of a group placed by hand, that stands at r in a room.
// Its top is none, for that is its tag, and moves it.
func (l *Line) sides(r, room Place) []Edge {
	return []Edge{
		{Place{r.X - 2, r.Y, 1, r.H}, "|", func(n int) {
			n = max(room.X-r.X, min(n, r.W-1))
			r.X, r.W, l.At = r.X+n, r.W-n, &r
		}},
		{Place{r.X + r.W + 1, r.Y, 1, r.H}, "|", func(n int) {
			n = min(n, room.X+room.W-r.X-r.W)
			r.W, l.At = max(1, r.W+n), &r
		}},
		{Place{r.X, r.Y + r.H, r.W, 1}, "/", func(n int) {
			n = min(n, room.Y+room.H-r.Y-r.H)
			r.H, l.At = max(2, r.H+n), &r
		}},
	}
}
