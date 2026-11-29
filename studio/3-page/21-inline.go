// inline is a part's text as the page shows it, from its runs: an address
// as code, the name a declaration declares bold, the rest as written; with
// no runs, its text.
func inline(n *outline.Node) string {
	if len(n.Runs) == 0 {
		return html.EscapeString(n.Text)
	}
	var b strings.Builder
	for _, r := range n.Runs {
		t := html.EscapeString(r.Text)
		switch r.Kind {
		case "addr":
			b.WriteString("<code>" + t + "</code>")
		case "name":
			b.WriteString("<b>" + t + "</b>")
		default:
			b.WriteString(t)
		}
	}
	return b.String()
}
