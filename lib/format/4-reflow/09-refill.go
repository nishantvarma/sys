// refill is a stretch's lines filled to right (fill). What leads its first
// line, an indent and an item's mark or a row's name, is kept as written,
// and its other lines hang at the text's column. It is nil for a row whose
// name a tab parts from its text, which is no row as written, though its
// reader reads one, and for a text with no word in it, such as a no-break
// space.
func refill(lines []string, s stretch, right int) []string {
	first := strings.TrimRight(lines[s.first-1], " ")
	body := strings.TrimLeft(first, " "+TAB)
	indent, lead := first[:len(first)-len(body)], body[:outline.Mark(body)]
	if s.kind == "row" && lead == "" {
		return nil
	}
	ws := words(body[len(lead):] + " " +
		strings.Join(lines[s.first:s.end-1], " "))
	if len(ws) == 0 {
		return nil
	}
	hang := indent + strings.Repeat(" ", utf8.RuneCountInString(lead))
	return fill(ws, indent+lead, hang, right)
}
