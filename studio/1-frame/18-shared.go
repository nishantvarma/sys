// shared gives two slots that share a room their shares of it: the one
// that wrote its share in the frame keeps it, and the other takes the
// rest; with none written, a takes the golden part. A frame has one at
// most (read).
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
