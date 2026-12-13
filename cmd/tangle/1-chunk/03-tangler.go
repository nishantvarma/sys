type tangler struct {
	root     string // the root's name, which an error in it names
	chunks   map[string]chunk
	placed   map[string]bool // named by a ref, so no \<<others>> takes it
	swept    map[string]bool // taken by an \<<others>> already
	expanded map[string]bool // put in where a ref names it
}
