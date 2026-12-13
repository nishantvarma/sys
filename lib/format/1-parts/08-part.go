func part(l line, under []line, id string) *outline.Node {
	at := outline.At(id, l.n)
	if m := outline.Marked.FindStringSubmatch(l.text); m != nil {
		text, rest := hung(l.text[len(m[1]):], under, l.in+len(m[1]))
		n := &outline.Node{ID: at, Kind: "item", Text: text,
			Kids: parts(rest, id)}
		if box := m[3]; box != "" {
			n.Kind = "step"
			if box[1] == 'x' {
				n.Tags = []string{"done"}
			}
		}
		if num := m[2]; num != "" {
			n.Text, n.Runs = numbered(num+" ", text)
		}
		return n
	}
	if name, said, col := row(l); said != "" {
		said, rest := hung(said, under, col)
		kids := append([]*outline.Node{{ID: at, Kind: "para",
			Text: said}}, parts(rest, id)...)
		return &outline.Node{ID: at, Kind: "row", Text: name,
			Kids: kids}
	}
	if len(under) > 0 {
		return &outline.Node{ID: at, Kind: "section", Text: l.text,
			Kids: parts(under, id)}
	}
	return &outline.Node{ID: at, Kind: "para", Text: l.text}
}
