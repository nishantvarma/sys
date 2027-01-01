// show runs word, r say, on a thing, and on a desk takes the eye to its lens,
// way: the word alone leaves the eye where it was typed (`sh/lens:/the eye/`),
// and a key goes where it leads.
func (m *fm) show(way, word, thing string) {
	if m.spawn(false, word, thing) && m.desk {
		tree.Start(exec.Command("fr", "go", way))
	}
}
