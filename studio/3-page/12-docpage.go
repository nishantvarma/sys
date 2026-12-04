// docPage is the skeleton with a doc in it, the lens's render of a note, a
// program or a folder, that is no picture: its title, its name's with its
// NN- off (unnumbered) when it has none of its own, what is said of the
// title as the lead, its parts as the page's nodes (sheet), and the text
// it was read from, folded under them. Its look is the doc's own
// (docLook), under local (fill).
func docPage(root *outline.Node, skel, note, src string) string {
	parts, title := root.Kids, unnumbered(filepath.Base(note))
	var lead []*outline.Node
	if len(parts) > 0 && parts[0].Kind == "title" {
		title, lead, parts = parts[0].Text, parts[0].Kids, parts[1:]
	}
	s := &sheet{ids: map[string]int{"source": 1}} // docNodes' own
	fmt.Fprintf(&s.b, "<main>\n<h1>%s</h1>\n", html.EscapeString(title))
	if len(lead) > 0 {
		s.b.WriteString("<div class=\"lead\">\n")
		s.parts(lead, 1)
		s.b.WriteString("</div>\n")
	}
	s.parts(parts, 0)
	fmt.Fprintf(&s.b, docNodes, html.EscapeString(note),
		html.EscapeString(note), html.EscapeString(src))
	return fill(skel, title, docLook, s.b.String())
}
