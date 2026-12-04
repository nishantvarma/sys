// inline is a part's text as the page shows it, from its runs: an address
// as code, and a link to where it points; what its writer stresses
// strong, the name a declaration declares bold, the rest as written, an
// item's number too; with no runs, its text.
func inline(n *outline.Node) string {
	if len(n.Runs) == 0 {
		return html.EscapeString(n.Text)
	}
	var b strings.Builder
	for _, r := range n.Runs {
		t := html.EscapeString(r.Text)
		switch r.Kind {
		case "addr":
			if r.To != "" {
				to := html.EscapeString(r.To)
				t = `<a href="` + to + `">` + t + "</a>"
			}
			b.WriteString("<code>" + t + "</code>")
		case "strong":
			b.WriteString("<strong>" + t + "</strong>")
		case "name":
			b.WriteString("<b>" + t + "</b>")
		default:
			b.WriteString(t)
		}
	}
	return b.String()
}
