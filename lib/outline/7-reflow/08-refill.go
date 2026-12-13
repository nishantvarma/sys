// refill is a stretch's lines filled to right (fill). What leads its first
// line, an indent and an item's mark or a row's name, is kept as written,
// and its other lines hang at the text's column. It is nil for a row whose
// name a tab parts from its text, which is no row as written, though its
// reader reads one.
func refill(lines []string, s stretch, right int) []string {
	first := strings.TrimRight(lines[s.first-1], " ")
	body := strings.TrimLeft(first, " \t")
	indent, lead := first[:len(first)-len(body)], ""
	switch s.kind {
	case "item", "step":
		if m := marked.FindStringSubmatch(body); m != nil {
			lead = m[1]
		}
	case "row":
		_, said := Cut(body)
		if said == "" {
			return nil
		}
		lead = body[:len(body)-len(said)]
	}
	text := body[len(lead):]
	for _, l := range lines[s.first : s.end-1] {
		text += " " + strings.TrimSpace(l)
	}
	hang := indent + strings.Repeat(" ", utf8.RuneCountInString(lead))
	return fill(words(text), indent+lead, hang, right)
}
