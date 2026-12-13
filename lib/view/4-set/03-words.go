// words is a part's text as words, each its runs in their looks (runOf), for
// an address and the text around it are one word. What its writer stresses is
// bold, and a declared name is bold with the rest not, as a man page sets a
// declaration.
func words(n *outline.Node, fg string, bold bool) []*ink {
	if declares(n) {
		bold = false
	}
	var out []*ink
	word := &ink{}
	for _, r := range told(n) {
		p := runOf(r, fg, "",
			bold || r.Kind == "name" || r.Kind == "strong")
		for i, f := range strings.Split(p.Text, " ") {
			if i > 0 && len(word.runs) > 0 {
				out, word = append(out, word), &ink{}
			}
			if f != "" {
				p.Text = f
				word.put(p)
			}
		}
	}
	if len(word.runs) > 0 {
		out = append(out, word)
	}
	return out
}
