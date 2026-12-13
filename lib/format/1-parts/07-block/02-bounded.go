// bounded is the part that line i starts, and the line after it, where the
// part ends as its marks say and not as its indent does: a code at its fence,
// a table at its last |, and what a head of #s heads at the next (headed). It
// is nil for any other line.
func bounded(ls []line, i int, id string) (*outline.Node, int) {
	l, end := ls[i], i+1
	switch {
	case fence(l.text) != "":
		end = shut(ls, i)
		return code(l, ls[i+1:end], id), end + 1
	case tabled(ls[i:]):
		for end < len(ls) && strings.HasPrefix(ls[end].text, "|") {
			end++
		}
		return table(ls[i:end], id), end
	case head(l.text) > 0:
		end = headed(ls, i)
		return &outline.Node{ID: outline.At(id, l.n), Kind: "section",
			Text: strings.TrimLeft(l.text, "# "),
			Kids: parts(ls[i+1:end], id)}, end
	}
	return nil, end
}
