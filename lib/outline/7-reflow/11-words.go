// words is a text's words, but an address, what is between a pair of
// backticks, is one word, spaces and all, so a reference stays on one
// line, as ref reads it (`doc/rule/general/reference`). A backtick with no
// pair is a letter of its word, as Parts reads it (runs).
func words(text string) []string {
	var out []string
	open := -1 // the word an address opened in, while it is open
	for _, f := range strings.Fields(text) {
		if open >= 0 {
			out[len(out)-1] += " " + f
		} else {
			out = append(out, f)
		}
		if strings.Count(f, "`")%2 == 1 {
			if open < 0 {
				open = len(out) - 1
			} else {
				open = -1
			}
		}
	}
	if open >= 0 { // no pair: its words are words again
		out = append(out[:open], strings.Fields(out[open])...)
	}
	return out
}
