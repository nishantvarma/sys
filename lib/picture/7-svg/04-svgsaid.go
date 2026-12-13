// svgSaid writes what m carries beside its line, when it carries a word,
// in a group that carries its item's address, as a box's does.
func (m *arrow) svgSaid(s *strings.Builder) {
	if m.label == "" {
		return
	}
	fmt.Fprintf(s, `<g data-id="%s">`+"\n", html.EscapeString(m.at))
	text(s, m.said[0], m.said[1], m.anchor, "said", m.label)
	s.WriteString("</g>\n")
}
