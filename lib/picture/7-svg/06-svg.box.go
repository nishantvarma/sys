// svg draws b and what it holds, as the page draws its cards: on the
// ground at an even depth, raised at an odd one. The card and all in it
// are a group that carries its item's address, so that a click anywhere
// on it, its words too, names the innermost box (At). A lane has no title
// in it.
func (b *box) svg(s *strings.Builder, depth int) {
	look := "ground"
	if depth%2 == 1 {
		look = "raised"
	}
	fmt.Fprintf(s, `<g data-id="%s">`+"\n", html.EscapeString(b.at))
	defer s.WriteString("</g>\n")
	fmt.Fprintf(s, `<rect class="%s" x="%s" y="%s" width="%s"`+
		` height="%s" rx="6"/>`+"\n", look,
		px((float64(b.x)+0.5)*cellW), px((float64(b.y)+0.5)*cellH),
		px(float64(b.w-1)*cellW), px(float64(b.h-1)*cellH))
	row := float64(b.y) + 1.5
	if len(b.kids) == 0 {
		mid := float64(b.x) + float64(b.w)/2
		if depth > 0 {
			text(s, mid, row, "middle", "label", b.label)
			row++
		}
		for i, t := range b.lines {
			text(s, mid, row+float64(i), "middle", "note", t)
		}
		return
	}
	if depth > 0 {
		x := float64(b.x) + 2
		text(s, x, row, "start", "label", b.label)
		x += float64(runes(b.label) + 2)
		text(s, x, row, "start", "note", b.note)
	}
	for _, k := range b.kids {
		k.svg(s, depth+1)
	}
}
