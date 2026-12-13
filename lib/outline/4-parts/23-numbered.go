// numbered keeps an item's number as its first run, of kind mark, ahead of
// its text's runs.
func numbered(mark, text string) (string, []*Node) {
	text, rs := runs(text)
	if rs == nil {
		rs = []*Node{{Text: text}}
	}
	return mark + text, append([]*Node{{Kind: "mark", Text: mark}}, rs...)
}
