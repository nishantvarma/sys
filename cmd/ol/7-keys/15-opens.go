// opens is what enter opens (plumb): the file named by the word a click fell
// on, else by the address the cursor's row starts with (leads), as a reading
// list's item starts with its file (outline.Named). Otherwise it is the word,
// or with none the row's place (here).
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
