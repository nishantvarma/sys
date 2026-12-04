// add puts t at the end of the line, in fg on bg, "" for the ground's
// (put)
func (k *strip) add(t, fg, bg string, bold bool) *strip {
	return k.put(run{text: t, fg: fg, bg: bg, bold: bold})
}
