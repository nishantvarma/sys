// pull goes on with a drag held past the top or the foot of a terminal, as
// many rows at a time as it is past, for a hand held still sends no event. A
// key that cleared the mark ended it.
func (v *window) pull() {
	p := v.held
	if p == nil || p.term == nil || len(p.mark) < 2 ||
		v.selects != tty.KDrag {
		return
	}
	_, y := v.cellOf(p, v.at)
	if in := max(0, min(y, p.high-1)); in != y {
		p.term.Scroll(in - y)
		p.mark[1].Y = in - p.term.Back()
		v.wake(time.Now().Add(50 * time.Millisecond))
	}
}
