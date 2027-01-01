// linked are the boxes b is linked with in the rank before it, or after.
func (b *box) linked(before bool) (bs []*box) {
	if before {
		for _, l := range b.in {
			bs = append(bs, l.up)
		}
		return bs
	}
	for _, l := range b.out {
		bs = append(bs, l.low)
	}
	return bs
}
