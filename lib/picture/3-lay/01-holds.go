func (b *box) holds(x *box) bool {
	if b == x {
		return true
	}
	for _, k := range b.kids {
		if k.holds(x) {
			return true
		}
	}
	return false
}
