// put puts r at the end of the line, its fg "" for the foreground:
// neighbours in one look are one run, but an underlined one is a run of
// its own, as a terminal underlines a cell, and a beam starts one
func (k *strip) put(r run) *strip {
	if r.text == "" {
		return k
	}
	if r.fg == "" {
		r.fg = palette.Fore
	}
	k.w += len([]rune(r.text))
	if n := len(k.runs); n > 0 && !r.underline && !r.beam {
		if p := &k.runs[n-1]; p.fg == r.fg && p.bg == r.bg &&
			p.bold == r.bold && !p.underline {
			p.text += r.text
			return k
		}
	}
	k.runs = append(k.runs, r)
	return k
}
