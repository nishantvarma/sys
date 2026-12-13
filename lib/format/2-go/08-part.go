func (g *golang) part(kind, text string, pos token.Pos,
	doc *ast.CommentGroup) *outline.Node {
	n := &outline.Node{ID: g.at(pos), Kind: kind, Text: text}
	if doc == nil {
		return n
	}
	n.ID = g.at(doc.Pos())
	var ls []line
	for _, c := range doc.List {
		at := g.fs.Position(c.Pos()).Line - g.off
		for i, t := range strings.Split(comment(c.Text), NL) {
			ls = append(ls, lineOf(at+i, t))
		}
	}
	n.Kids = read(ls, g.id)
	return n
}
