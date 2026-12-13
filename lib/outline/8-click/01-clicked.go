// Clicked is what a right or a middle click on line i of a text names, at
// rune at counted from 1 (`doc/design/mouse`). It is the selection when the
// click falls in it, as acme's buttons take it; else the file named by
// what stands between the backticks around it, by the target of the
// markdown link it falls on, or by the word there (Named); else the word.
// A text is a tree of lines as ed draws one: its id is the file's path,
// each line's runs mark the selection and the cursor, and a line holds
// runs only where one of them is. ed's terminal view and gio's window ask
// it alike.
func Clicked(text *Node, i, at int) string {
	if i < 0 || i >= len(text.Kids) {
		return ""
	}
	ln := text.Kids[i]
	r := 0
	for _, run := range ln.Runs {
		n := len([]rune(run.Text))
		if at-1 >= r && at-1 < r+n {
			if run.Sel {
				return Selected(text)
			}
			break
		}
		r += n
	}
	line := []rune(ln.Text)
	word := Word(line, at-1)
	for _, s := range []string{quoted(line, at-1), target(line, at-1),
		word} {
		if p := Named(text.ID, s); p != "" {
			return p
		}
	}
	return word
}
