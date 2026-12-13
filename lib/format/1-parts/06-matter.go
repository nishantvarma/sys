// matter splits front matter off a note's lines. Between a first line of
// --- and the next, each key: value is a row, and a line indented under it
// is more of the value. A note that does not start so, or holds any other
// line there, has no matter, and its lines come back whole.
func matter(ls []line, id string) ([]*outline.Node, []line) {
	dashes := func(l line) bool { return l.text == "---" && l.in == 0 }
	if len(ls) == 0 || !dashes(ls[0]) {
		return nil, ls
	}
	end := slices.IndexFunc(ls[1:], dashes) + 1
	if end == 0 {
		return nil, ls
	}
	var rows []*outline.Node
	for _, l := range ls[1:end] {
		key, value, ok := strings.Cut(l.text, ":")
		switch {
		case l.text == "":
		case l.in == 0 && ok:
			said := &outline.Node{ID: outline.At(id, l.n),
				Kind: "para", Text: strings.TrimSpace(value)}
			rows = append(rows, &outline.Node{ID: said.ID,
				Kind: "row", Text: key,
				Kids: []*outline.Node{said}})
		case l.in > 0 && len(rows) > 0:
			said := rows[len(rows)-1].Kids[0]
			said.Text = strings.TrimSpace(said.Text + " " + l.text)
		default:
			return nil, ls
		}
	}
	spans(rows)
	return rows, ls[end+1:]
}
