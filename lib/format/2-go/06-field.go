func (g *golang) field(kind string, f *ast.Field) *outline.Node {
	n := g.part(kind, g.text(f.Pos(), f.Type.End()), f.Pos(),
		cmp.Or(f.Doc, f.Comment))
	if len(f.Names) > 0 {
		g.named(n, f.Pos(), f.Names[0])
	}
	return n
}
