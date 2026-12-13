// parse reads src as Go, with a package clause put before a chunk's, for Go's
// parser takes none without. The error is the first, on the line the file has
// it.
func parse(src []byte, id string) (*golang, error) {
	g := &golang{fs: token.NewFileSet(), src: src, id: id}
	if _, err := parser.ParseFile(token.NewFileSet(), id, src,
		parser.PackageClauseOnly); err != nil {
		g.off, g.src = 1, append([]byte("package chunk"+NL), src...)
	}
	var err error
	g.file, err = parser.ParseFile(g.fs, id, g.src, parser.ParseComments)
	if list, ok := err.(scanner.ErrorList); ok {
		e := list[0]
		err = fmt.Errorf("%s: %s", outline.At(id, e.Pos.Line-g.off),
			e.Msg)
	}
	return g, err
}
