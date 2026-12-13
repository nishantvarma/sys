// golang is a Go file being read: file is as much of it as parses, and off the
// lines put before its source, one for a chunk's package clause.
type golang struct {
	fs   *token.FileSet
	file *ast.File
	src  []byte
	id   string
	off  int
}
