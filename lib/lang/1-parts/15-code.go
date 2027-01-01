// code is a fence and the lines in it, as written; but a flowchart that the
// fence calls mermaid is drawn, when all of it can be (pic.Draw).
func code(l line, ls []line, id string) *tree.Node {
	var out []string
	for _, r := range ls {
		pad := ""
		if r.text != "" {
			pad = strings.Repeat(" ", max(0, r.in-l.in))
		}
		out = append(out, pad+r.text)
	}
	text := strings.Join(out, NL)
	if strings.Trim(l.text, "`~ ") == "mermaid" {
		if drawn, err := pic.Draw(text); err == nil {
			text = drawn
		}
	}
	return &tree.Node{ID: tree.At(id, l.n), Kind: "code", Text: text}
}
