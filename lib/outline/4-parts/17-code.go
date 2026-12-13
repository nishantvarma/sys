func code(ls []line, in int, at string) *Node {
	var out []string
	for _, l := range ls {
		pad := ""
		if l.text != "" {
			pad = strings.Repeat(" ", max(0, l.in-in))
		}
		out = append(out, pad+l.text)
	}
	return &Node{ID: at, Kind: "code", Text: strings.Join(out, "\n")}
}
