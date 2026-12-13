func (k *strip) pad(to int, bg string) *strip {
	return k.add(strings.Repeat(" ", max(0, to-k.w)), "", bg, false)
}
