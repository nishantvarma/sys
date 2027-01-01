// cut is a text in pieces, cut at each op that stands in no brackets.
func cut(text string, op rune) (out []string) {
	from, deep := 0, 0
	for i, c := range text {
		switch {
		case c == '(':
			deep++
		case c == ')':
			deep--
		case c == op && deep == 0:
			out, from = append(out, text[from:i]), i+1
		}
	}
	return append(out, text[from:])
}
