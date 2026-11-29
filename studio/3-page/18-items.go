// items sets a list's items and steps, a step ticked when done, as the
// page's todo sets them, each with its parts in it.
func (s *sheet) items(ns []*outline.Node, depth int) {
	s.b.WriteString("<ul>\n")
	for _, n := range ns {
		class := ""
		switch {
		case n.Kind == "step" && slices.Contains(n.Tags, "done"):
			class = ` class="step done"`
		case n.Kind == "step":
			class = ` class="step"`
		}
		fmt.Fprintf(&s.b, "<li%s>%s\n", class, inline(n))
		s.parts(n.Kids, depth+1)
		s.b.WriteString("</li>\n")
	}
	s.b.WriteString("</ul>\n")
}
