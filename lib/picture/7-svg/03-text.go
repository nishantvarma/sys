// text writes t at x, y, in cells, its anchor there, with the look its
// class gives it.
func text(s *strings.Builder, x, y float64, anchor, class, t string) {
	fmt.Fprintf(s, `<text class="%s" x="%s" y="%s" text-anchor="%s">%s`+
		`</text>`+"\n", class, px(x*cellW), px(y*cellH), anchor,
		html.EscapeString(t))
}
