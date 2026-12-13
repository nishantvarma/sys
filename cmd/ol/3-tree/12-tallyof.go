// tallyOf is what a lens's tree says of itself in a word: a diff's lines added
// and removed, +2 −1, or with none its files, how many; else how many parts it
// holds; nothing when it has none, or the lens only says why.
func tallyOf(lens string, t *outline.Node) string {
	add, del, files, n := 0, 0, 0, 0
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, k := range ns {
			switch k.Kind {
			case "add":
				add++
			case "del":
				del++
			case "file":
				files++
			}
			n++
			walk(k.Kids)
		}
	}
	walk(t.Kids)
	switch {
	case len(t.Kids) > 0 && t.Kids[0].Kind == "waits":
		return ""
	case add+del > 0:
		return fmt.Sprintf("+%d −%d", add, del)
	case lens == "diff" && files == 0:
		return ""
	case lens == "diff":
		n = files
	}
	return strconv.Itoa(n)
}
