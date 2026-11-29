// head sets a part of any other kind, a section's or a declaration, as a
// node of the page when it holds parts: its text the heading, a
// declaration's as code, an h2, or an h3 under another, and its parts in
// it; one that holds none is a line in the same look.
func (s *sheet) head(n *outline.Node, depth int) {
	text := inline(n)
	if slices.ContainsFunc(n.Runs, declared) {
		text = "<code>" + text + "</code>"
	}
	if len(n.Kids) == 0 {
		fmt.Fprintf(&s.b, "<p>%s</p>\n", text)
		return
	}
	h := "h2"
	if depth > 0 {
		h = "h3"
	}
	fmt.Fprintf(&s.b, "<details id=\"%s\" open>\n<summary><%s>%s</%s>"+
		"</summary>\n<div>\n", s.id(n), h, text, h)
	s.parts(n.Kids, depth+1)
	s.b.WriteString("</div>\n</details>\n")
}
