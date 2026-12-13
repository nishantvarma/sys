func (k *ink) pad(to int, bg string) *ink {
	if k.w < to {
		k.add(strings.Repeat(" ", to-k.w), "", bg, false)
	}
	return k
}
