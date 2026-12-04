// rendered is the thing as it is made for the eye, a tree a view folds,
// each part named by its line, so that a key on a row is a key on that
// line: a folder's entries, and theirs, read whole (listed); else its
// parts as the reader for its kind reads them (readerOf), and what its
// reader cannot read, a line half typed, as far as it can, and else by
// its indent (fallback), the word saying where the reader stopped. A note
// written as its parts and the messages between them makes its picture
// instead, which the view lays out as sys/picture does.
func rendered(th thing) (*outline.Node, string, error) {
	if th.dir {
		return listed(th, "outline", "a folder, by its entries")
	}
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
