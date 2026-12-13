func (k *ink) add(s, fg, bg string, bold bool) *ink {
	r := Run{Text: s, Color: fg, Ground: bg, Bold: bold}
	k.runs = append(k.runs, r)
	k.w += tty.Width(s)
	return k
}
