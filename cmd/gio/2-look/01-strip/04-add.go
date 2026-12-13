func (k *strip) add(t, fg, bg string, bold bool) *strip {
	return k.put(run{text: t, fg: fg, bg: bg, bold: bold})
}
