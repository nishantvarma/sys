// parsed is a file's tree, by the reader for its kind (readerOf), or why it
// has none. A reader that stops, at a line half typed, keeps what it read, and
// its word says where; with nothing read, the fallback reads the lines by
// their indent.
func parsed(th thing) (*outline.Node, string, error) {
	if th.note == "" {
		return nil, "its parts", th.why
	}
	r, _ := readerOf(th)
	word := r.thing + ", by " + r.by
	kids, err := r.read(bytes.NewReader(th.text), th.note)
	if err != nil {
		word += ": " + err.Error()
	}
	if kids == nil {
		kids, _ = fallback.read(bytes.NewReader(th.text), th.note)
	}
	return &outline.Node{Kind: "outline", Kids: kids}, word, nil
}
