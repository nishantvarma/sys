// opens is what enter opens (plumb): the word a click fell on in a part's
// text, else the address the cursor's row starts with (leads), as an item
// of a reading list starts with its file, each when it names a file from
// the note it is in (outline.Named), which o then opens by its kind; else
// the word, or with none the row's place (here).
func (l *lensing) opens(word string) string {
	at := l.here()
	note, _ := outline.Address(at)
	said := word
	if said == "" && l.made.tree != nil {
		said = leads(l.made.tree, at)
	}
	if p := outline.Named(note, said); p != "" {
		return p
	}
	return cmp.Or(word, at)
}
