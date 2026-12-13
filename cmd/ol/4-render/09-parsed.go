// parsed is a file's tree, by the reader for its kind (readerOf), or why it
// has none. A reader that stops, at a line half typed, keeps what it read, and
// its word says where; with nothing read, the fallback reads the lines by
// their indent. A note written as parts and the messages between them makes
// its picture instead, as sys/picture lays it out.
func parsed(th thing) (*outline.Node, string, error) {
	if th.note == "" {
		return nil, "its parts", th.why
	}
	r, known := readerOf(th)
	if known && r.suffix == "" { // a note's reader
		items := outline.Text(bytes.NewReader(th.text), th.note)
		if picture.Pictured(items) {
			return &outline.Node{Kind: "picture", Kids: items},
				"a note's picture", nil
		}
	}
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
