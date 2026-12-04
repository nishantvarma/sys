// parts sets parts on the sheet, depth heads deep, each by its kind, as
// the terminal sets them for the eye (`view/set.go:/A part's text is set/`):
// a paragraph a p, a code as written, a pre; rows side by side (rows), and
// a list's items and steps (items); any other kind, a section's or a
// declaration, a head (head).
func (s *sheet) parts(ns []*outline.Node, depth int) {
	for len(ns) > 0 {
		n, k := ns[0], 1
		switch n.Kind {
		case "para":
			fmt.Fprintf(&s.b, "<p>%s</p>\n", inline(n))
		case "code":
			fmt.Fprintf(&s.b, "<pre>%s</pre>\n",
				html.EscapeString(n.Text))
		case "row":
			k = among(ns, "row")
			s.rows(ns[:k], depth)
		case "item", "step":
			k = among(ns, "item", "step")
			s.items(ns[:k], depth)
		default:
			s.head(n, depth)
		}
		ns = ns[k:]
	}
}
