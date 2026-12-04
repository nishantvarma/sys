// thing is what the lens is on: the address cur names, the path in it,
// and the note it names (outline.Note), with its text, ed's while ed holds
// it unsaved (noted) and the file's else; or, when the path is a folder,
// which the lens reads whole (listed), the note ed holds unsaved in it, if
// any. With neither, why says why: a file gone, or one that is no note a
// person types.
type thing struct {
	at, path string
	dir      bool
	note     string
	text     []byte
	held     bool
	why      error
}
