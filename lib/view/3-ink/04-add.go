func (k *ink) add(s, fg, bg string, bold bool) *ink {
	return k.put(Run{Text: s, Color: fg, Ground: bg, Bold: bold})
}
