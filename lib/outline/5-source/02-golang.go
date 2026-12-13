// golang is a Go file being read. off is the lines put before its source,
// one for a chunk's package clause.
type golang struct {
	fs  *token.FileSet
	src []byte
	id  string
	off int
}
