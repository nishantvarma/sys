// Named is what a middle press at a cell hands to a shell: the word there,
// whole where it names a file from the row, or with no word the row's
// address, where it names a place (tree.Placed); else "".
func (v *Term) Named(x, y int) string {
	id, word := v.At(x, y), v.word(x, y)
	path, _ := tree.Address(id)
	if word == "" && tree.Placed(id) {
		return id
	}
	return cmp.Or(tree.Named(path, word), word)
}
