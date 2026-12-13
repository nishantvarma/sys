// patched is what the commit hash changed, against its first parent: the
// commit as the history has it, and under it its files, as changed reads them.
// No line of it is a place, for the files are not as the commit left them.
func patched(top, hash string) (*outline.Node, string, []string, error) {
	const word = "what the commit changed, as git says it"
	cs, err := commits(top, "-1", hash)
	if err != nil {
		return nil, word, nil, err
	}
	diff, err := git(top, "", slices.Concat([]string{"show", "--format=",
		"-m", "--first-parent"}, diffArgs[1:], []string{hash})...)
	if err != nil {
		return nil, word, nil, err
	}
	root := &outline.Node{ID: top, Kind: "outline", Text: top}
	for _, c := range cs {
		c.n.Kids = changed(top, c.n.ID, string(diff),
			func(string) bool { return true })
		tallied(c.n)
		root.Kids = append(root.Kids, c.n)
	}
	return root, word, nil, nil
}
