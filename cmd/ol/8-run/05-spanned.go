// spanned is the address of a part whole, note:5,9 for one that starts at
// note:5: it runs to the line before the next part, next, or to its text's
// end, but for the blank lines between them. texts are the lines of the texts
// read so far, by path.
func spanned(texts map[string][]string, id, next string) string {
	path, from := outline.Address(id)
	if from == 0 {
		return id
	}
	if _, ok := texts[path]; !ok {
		b, _ := os.ReadFile(path)
		texts[path] = linesOf(b)
	}
	to := len(texts[path])
	if p, l := outline.Address(next); p == path && l > 0 {
		to = l - 1
	}
	for to > from && strings.TrimSpace(texts[path][to-1]) == "" {
		to--
	}
	if to <= from {
		return id
	}
	return id + "," + strconv.Itoa(to)
}
