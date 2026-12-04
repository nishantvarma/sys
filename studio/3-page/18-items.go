// items sets a list's items and steps, a step ticked when done, as the
// page's todo sets them, and an item its writer numbered by its number in
// its dot's place, each with its parts in it.
func (s *sheet) items(ns []*outline.Node, depth int) {
	s.b.WriteString("<ul>\n")
	for _, n := range ns {
		class := ""
		switch {
		case n.Kind == "step" && slices.Contains(n.Tags, "done"):
			class = ` class="step done"`
		case n.Kind == "step":
			class = ` class="step"`
		case len(n.Runs) > 0 && n.Runs[0].Kind == "mark":
			class = ` class="num"`
		}
		fmt.Fprintf(&s.b, "<li%s>%s\n", class, inline(n))
		s.parts(n.Kids, depth+1)
		s.b.WriteString("</li>\n")
	}
	s.b.WriteString("</ul>\n")
}
