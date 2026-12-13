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
func Go(r io.Reader, id string) ([]*Node, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	fs, off := token.NewFileSet(), 0
	if _, err := parser.ParseFile(token.NewFileSet(), id, src,
		parser.PackageClauseOnly); err != nil {
		off, src = 1, append([]byte("package chunk\n"), src...)
	}
	f, err := parser.ParseFile(fs, id, src, parser.ParseComments)
	if f == nil {
		return nil, err
	}
	if list, ok := err.(scanner.ErrorList); ok && len(list) > 0 {
		e := list[0]
		err = fmt.Errorf("%s: %s", At(id, e.Pos.Line-off), e.Msg)
	}
	g := &golang{fs: fs, src: src, id: id, off: off}
	var out []*Node
	if off == 0 {
		title := "package " + f.Name.Name
		out = append(out, g.part("title", title, f.Package, f.Doc))
	}
	types := map[string]*Node{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			to := &out // where its specs go: under it, in a group
			if d.Lparen.IsValid() {
				grp := g.group(d)
				out, to = append(out, grp), &grp.Kids
			}
			for _, s := range d.Specs {
				n := g.spec(d, s)
				*to = append(*to, n)
				if t, ok := s.(*ast.TypeSpec); ok {
					types[t.Name.Name] = n
				}
			}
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
