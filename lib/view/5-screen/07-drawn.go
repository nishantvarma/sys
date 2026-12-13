// drawn is what show writes in a region: each row put at its own corner and
// padded to the region's width, so that nothing beside it is touched.
func (v *Term) drawn(word string) string {
	w, _ := v.Size()
	var b strings.Builder
	for i, l := range v.page(word) {
		b.WriteString(tty.Goto(v.y+i+1, v.x+1) + l.text() + tty.Sgr0)
		b.WriteString(strings.Repeat(" ", max(0, w-l.ink.w)))
	}
	return b.String()
}
