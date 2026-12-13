// page is the screen as its h lines, word on the bottom one. It keeps the
// lines above the bottom for At.
func (v *Term) page(word string) []line {
	w, h := v.Size()
	lines, bottom := v.screen(word, w, h)
	v.drew = lines[:min(len(lines), max(0, h-1))]
	if h < 1 {
		return nil
	}
	out := append([]line(nil), v.drew...)
	for len(out) < h-1 {
		out = append(out, blank(w))
	}
	return append(out, bottom)
}
