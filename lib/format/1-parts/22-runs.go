// runs is a part's text with its marks dropped, and its runs, the pieces
// of it that say more than the rest: what is between a pair of backticks
// is an address, of kind addr; what is between a pair of ** is stressed
// (stressed); a link is an address too (linked). There are no runs when no
// piece says more.
func runs(text string) (string, []*outline.Node) {
	cut := strings.Split(text, "`")
	if len(cut) < 3 { // no pair: a backtick is a letter
		cut = []string{text}
	}
	var out []*outline.Node
	for i, c := range cut {
		switch {
		case i%2 == 0 || i == len(cut)-1:
			out = append(out, linked(stressed(c))...)
		case c != "":
			out = append(out, &outline.Node{Kind: "addr", Text: c})
		}
	}
	says := func(r *outline.Node) bool { return r.Kind != "" }
	if !slices.ContainsFunc(out, says) {
		return text, nil
	}
	var b strings.Builder
	for _, r := range out {
		b.WriteString(r.Text)
	}
	return b.String(), out
}
