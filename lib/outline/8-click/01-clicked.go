// Clicked is what a right or a middle click on line i of a text names, at
// rune at counted from 1 (`doc/design/mouse.md`). It is the selection when the
// click falls in it, as acme's buttons take it; else the file named by
// what stands between the backticks around it, by the target of the
// markdown link it falls on, or by the word there (Named); else the word.
// A text is a tree of lines as ed draws one: its id is the file's path, a
// line has none, for its address is that path and its place (At), each line's
// runs mark the selection and the cursor, and a line holds runs only where one
// of them is. ed's terminal view and gio's window ask it alike.
func Clicked(text *Node, i, at int) string {
	if i < 0 || i >= len(text.Kids) {
		return ""
	}
	if Inside(text, i, at) {
		return Selected(text)
	}
	line := []rune(text.Kids[i].Text)
	word := Word(line, at-1)
	for _, s := range []string{quoted(line, at-1), target(line, at-1),
		word} {
		if p := Named(text.ID, s); p != "" {
			return p
		}
	}
	return word
}
