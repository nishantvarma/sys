// SVG is the picture on a page: the lanes and their boxes, the messages
// over them, and what the messages say over those. A cell is cellW by
// cellH px, and the colours are the page's, by class (Style).
func (f *Picture) SVG() string {
	var s strings.Builder
	w, h := f.w*cellW, f.h*cellH
	fmt.Fprintf(&s, `<svg class="picture" viewBox="0 0 %d %d" width="%d"`+
		` height="%d" role="img" aria-label="%s">`+"\n",
		w, h, w, h, html.EscapeString(f.Title))
	for _, l := range f.lanes {
		f.svgLane(&s, l)
	}
	for _, m := range f.arrows {
		m.svg(&s)
	}
	for _, m := range f.arrows {
		m.svgSaid(&s)
	}
	s.WriteString("</svg>")
	return s.String()
}
