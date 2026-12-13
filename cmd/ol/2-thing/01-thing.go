// thing is what the lens is on: the address at, its path, and the note there
// (outline.Note) with its text, ed's while ed holds it unsaved (held). For a
// folder, note is the one ed holds unsaved in it, if any. why says why there
// is no note.
type thing struct {
	at, path string
	dir      bool
	note     string
	text     []byte
	held     bool
	why      error
}
