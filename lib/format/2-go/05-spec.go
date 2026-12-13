// spec reads a type or a value a declaration holds. Standing alone, it
// reads from its word, type or const; in a group, from its name. Its doc
// is its own, else its declaration's when it stands alone, else the
// comment after it.
func (g *golang) spec(d *ast.GenDecl, s ast.Spec) *outline.Node {
	from, doc := d.Pos(), d.Doc
	if d.Lparen.IsValid() {
		from, doc = s.Pos(), nil
	}
	switch s := s.(type) {
	case *ast.TypeSpec:
		n := g.part("type", g.text(from, opening(s)), from,
			cmp.Or(s.Doc, doc, s.Comment))
		g.named(n, from, s.Name)
		switch t := s.Type.(type) {
		case *ast.StructType:
			for _, f := range t.Fields.List {
				n.Kids = append(n.Kids, g.field("value", f))
			}
		case *ast.InterfaceType:
			for _, f := range t.Methods.List {
				n.Kids = append(n.Kids, g.field("func", f))
			}
		}
		return n
	case *ast.ValueSpec:
		end := s.End()
		if g.fs.Position(from).Line != g.fs.Position(end).Line {
			end = g.lineEnd(from)
		}
		n := g.part("value", g.text(from, end), from,
			cmp.Or(s.Doc, doc, s.Comment))
		g.named(n, from, s.Names[0])
		return n
	}
	return nil
}
