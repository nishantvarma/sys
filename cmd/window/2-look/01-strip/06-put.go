// put puts r at the end of the line. A rune two columns wide is followed by a
// blank, the column its glyph covers too. Neighbours in one look join into one
// run, but an underlined run stays one of its own, as a terminal underlines
// each cell, a cursor starts a new run, and a block is one of its own.
func (k *strip) put(r run) *strip {
	if r.text == "" {
		return k
	}
	if r.fg == "" {
		r.fg = palette.Fore
	}
	var b strings.Builder
	for _, c := range r.text {
		b.WriteRune(c)
		if tty.Width(string(c)) == 2 {
			b.WriteByte(' ')
		}
	}
	r.text = b.String()
	k.w += len([]rune(r.text))
	if n := len(k.runs); n > 0 && !r.underline && r.cur == none {
		if p := &k.runs[n-1]; p.fg == r.fg && p.bg == r.bg &&
			p.bold == r.bold && !p.underline && p.cur != block {
			p.text += r.text
			return k
		}
	}
	k.runs = append(k.runs, r)
	return k
}
