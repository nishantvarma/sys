func (g *golang) group(d *ast.GenDecl, specs []*tree.Node) *tree.Node {
	kind := "value"
	if d.Tok == token.TYPE {
		kind = "type"
	}
	n := g.part(kind, d.Tok.String(), d.Pos(), d.Doc)
	n.Kids = append(n.Kids, specs...)
	return n
}
