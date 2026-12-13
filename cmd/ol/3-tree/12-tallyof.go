// tallyOf is what a lens's tree says of itself in a word: a diff's lines added
// and removed, +2 −1 (changes), or with none its files, how many; else how
// many parts it holds; nothing when it has none, or the lens only says why.
func tallyOf(lens string, t *outline.Node) string {
	if len(t.Kids) > 0 && t.Kids[0].Kind == "waits" {
		return ""
	}
	if c := changes(t); c != "" {
		return c
	}
	files, n := 0, 0
	every(t.Kids, func(k *outline.Node) {
		if k.Kind == "file" {
			files++
		}
		n++
	})
	switch {
	case n == 0, lens == "diff" && files == 0:
		return ""
	case lens == "diff":
		n = files
	}
	return strconv.Itoa(n)
}
