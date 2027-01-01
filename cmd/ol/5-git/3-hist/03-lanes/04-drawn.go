// drawn is the row of the commit at hand: the lanes' marks, a line across from
// the first of them to the last, and the lanes that go on past it.
func drawn(ls []lane) string {
	lo, hi := len(ls), 0
	for i, l := range ls {
		if l.mark != 0 {
			lo, hi = min(lo, i), i
		}
	}
	var b strings.Builder
	for i, l := range ls {
		across, goes := lo < i && i < hi, l.waits != ""
		switch {
		case l.mark != 0:
			b.WriteRune(l.mark)
		case goes && across:
			b.WriteRune('┼')
		case goes:
			b.WriteRune('│')
		case across:
			b.WriteRune('─')
		default:
			b.WriteRune(' ')
		}
		if lo <= i && i < hi {
			b.WriteRune('─')
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.TrimRight(b.String(), " ")
}
