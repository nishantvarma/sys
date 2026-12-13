// code is a fence and the lines in it, as written; but a flowchart that the
// fence calls mermaid is drawn, when all of it can be (picture.Draw).
func code(l line, ls []line, at string) *Node {
	var out []string
	for _, r := range ls {
		pad := ""
		if r.text != "" {
			pad = strings.Repeat(" ", max(0, r.in-l.in))
		}
		out = append(out, pad+r.text)
	}
	text := strings.Join(out, "\n")
	if strings.Trim(l.text, "`~ ") == "mermaid" {
		if drawn, err := picture.Draw(text); err == nil {
			text = drawn
		}
	}
	return &Node{ID: at, Kind: "code", Text: text}
}
