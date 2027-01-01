// fallback is the reader for a kind none reads, and for what a reader cannot
// read: a text's lines by their indent.
var fallback = reader{thing: "a text", by: "its indent",
	read: func(r io.Reader, id string) ([]*tree.Node, error) {
		return tree.Text(r, id), nil
	}}
