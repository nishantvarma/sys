func (g *golang) group(d *ast.GenDecl) *Node {
	kind := "value"
	if d.Tok == token.TYPE {
		kind = "type"
	}
	return g.part(kind, d.Tok.String(), d.Pos(), d.Doc)
}
