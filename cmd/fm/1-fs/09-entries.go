// entries are dir's rows. . and .., which ReadDir never lists, come first,
// as handles on the folder and its parent, so there is always a row; dotfiles
// show only if hidden.
func entries(dir string, hidden bool) []entry {
	rows := []entry{
		{name: ".", path: dir, dir: true},
		{name: "..", path: filepath.Dir(dir), dir: true},
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return rows
	}
	for _, e := range ents {
		if hidden || !strings.HasPrefix(e.Name(), ".") {
			rows = append(rows, entryOf(dir, e))
		}
	}
	slices.SortStableFunc(rows[2:], func(a, b entry) int {
		return cmp.Or(rank(a)-rank(b), strings.Compare(
			strings.ToLower(a.name), strings.ToLower(b.name)))
	})
	return rows
}
