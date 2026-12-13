// stressed is text with no address in it as its runs: what is between a
// pair of ** is of kind strong, its stars dropped, and a ** with no pair
// is kept as a letter. A pair holds its words tight, with no space just
// inside its stars and no letter just after; when one does not, as code's
// ** does in f(**a), g(**b), the text stresses nothing.
func stressed(text string) []*outline.Node {
	cut := strings.Split(text, "**")
	var out []*outline.Node
	for i, c := range cut {
		kind := ""
		switch {
		case i%2 == 0:
		case i == len(cut)-1: // after a ** with no pair
			c = "**" + c
		case c == "" || c != strings.TrimSpace(c) || wordy(cut[i+1]):
			return []*outline.Node{{Text: text}}
		default:
			kind = "strong"
		}
		if c != "" {
			out = append(out, &outline.Node{Kind: kind, Text: c})
		}
	}
	return out
}
