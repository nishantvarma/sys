// named sets the runs of n's text: the name it declares, of kind name, and
// the text around it. It sets none when the text, as written, does not
// hold the name where its source does.
func (g *golang) named(n *tree.Node, from token.Pos, name *ast.Ident) {
	before := g.text(from, name.Pos())
	if before != "" {
		before += " "
	}
	rest, ok := strings.CutPrefix(n.Text, before+name.Name)
	if !ok {
		return
	}
	var runs []*tree.Node
	for _, r := range []*tree.Node{{Text: before},
		{Kind: "name", Text: name.Name}, {Text: rest}} {
		if r.Text != "" {
			runs = append(runs, r)
		}
	}
	n.Runs = runs
}
