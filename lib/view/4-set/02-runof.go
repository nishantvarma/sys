// runOf is run r of a part's text as the view draws it, fg the part's colour:
// an address is a link, underlined.
func runOf(r *outline.Node, fg, bg string, bold bool) Run {
	k := Run{Text: printable(r.Text), Color: fg, Ground: bg, Bold: bold}
	if r.Kind == "addr" {
		k.Color, k.Under, k.To = palette.Link, true, r.To
	}
	return k
}
