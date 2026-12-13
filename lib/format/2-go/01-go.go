// Go reads Go source as its declarations, as Parts reads a note, a part
// each, of a kind a view draws it by:
//
//	title  the package clause, its doc under it
//	type   a type, its fields and its methods under it
//	func   a func, a method, or an interface's method
//	value  a const, a var, or a struct's field
//
// A part's text is its own line as written, a func's up to its body, and
// the name it declares is a run of kind name. Its doc comment is read as a
// note (Parts), whose parts come first under it. A group, const ( … ), is
// a part of its own, with its word as its text and its specs under it. A
// tangle chunk, a declaration with no package clause
// (`doc/arch.md:/each file holds one Go declaration/`), reads as one. Each
// part's id is id:n, where n is the line it starts on, or its doc's first
// line when it has one. Source that does not parse still reads as far as
// it does, and the error says where it stops, as the file numbers its
// lines.
func Go(r io.Reader, id string) ([]*outline.Node, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	g, err := parse(src, id)
	var out []*outline.Node
	if f := g.file; g.off == 0 {
		title := "package " + f.Name.Name
		out = append(out, g.part("title", title, f.Package, f.Doc))
	}
	types := map[string]*outline.Node{}
	for _, d := range g.file.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			var specs []*outline.Node
			for _, s := range d.Specs {
				n := g.spec(d, s)
				specs = append(specs, n)
				if t, ok := s.(*ast.TypeSpec); ok {
					types[t.Name.Name] = n
				}
			}
			if d.Lparen.IsValid() {
				specs = []*outline.Node{g.group(d, specs)}
			}
			out = append(out, specs...)
		case *ast.FuncDecl:
			sig := g.text(d.Pos(), body(d))
			n := g.part("func", sig, d.Pos(), d.Doc)
			g.named(n, d.Pos(), d.Name)
			if t := types[recv(d)]; t != nil {
				t.Kids = append(t.Kids, n)
			} else {
				out = append(out, n)
			}
		}
	}
	return out, err
}
