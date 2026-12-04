// rows sets rows side by side, a list of two columns: each name, and beside
// it what is said of it, its parts.
func (s *sheet) rows(ns []*outline.Node, depth int) {
	s.b.WriteString("<dl class=\"rows\">\n")
	for _, n := range ns {
		fmt.Fprintf(&s.b, "<dt>%s</dt>\n<dd>",
			html.EscapeString(n.Text))
		s.parts(n.Kids, depth+1)
		s.b.WriteString("</dd>\n")
	}
	s.b.WriteString("</dl>\n")
}
