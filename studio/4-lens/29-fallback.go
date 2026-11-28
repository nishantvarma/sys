// fallback is the reader for a kind none reads, and for what a reader
// cannot read: a text's lines by their indent (outline.Text).
var fallback = reader{thing: "a text", by: "its indent",
	read: func(r io.Reader, id string) ([]*outline.Node, error) {
		return outline.Text(r, id), nil
	}}
