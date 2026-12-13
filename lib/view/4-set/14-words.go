// words is a part's text as words, each its pieces in their looks: an address
// as a link, what its writer stresses bold, and a declared name bold with the
// rest not, as a man page sets a declaration.
func words(n *outline.Node, fg string, bold bool) [][]piece {
	if declares(n) {
		bold = false
	}
	var out [][]piece
	var cur []piece
	for _, r := range told(n) {
		p := piece{fg: fg, bold: bold}
		switch r.Kind {
		case "addr":
			p.fg, p.under, p.to = palette.Link, true, r.To
		case "name", "strong":
			p.bold = true
		}
		for i, f := range strings.Split(printable(r.Text), " ") {
			if i > 0 && len(cur) > 0 {
				out, cur = append(out, cur), nil
			}
			if f != "" {
				p.text = f
				cur = append(cur, p)
			}
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}
