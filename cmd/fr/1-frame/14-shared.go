// shared splits a room between a and b: a share the frame wrote is kept
// and the other takes the rest; with none, a takes the golden part.
func shared(a, b *slot) {
	switch {
	case a.share > 0:
		b.share = 100 - a.share
	case b.share > 0:
		a.share = 100 - b.share
	default:
		a.share, b.share = golden, 100-golden
	}
}
