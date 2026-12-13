// numbered keeps an item's number as its first run, of kind mark, ahead of
// its text's runs.
func numbered(mark, text string) (string, []*outline.Node) {
	text, rs := runs(text)
	if rs == nil {
		rs = []*outline.Node{{Text: text}}
	}
	return mark + text, append([]*outline.Node{{Kind: "mark", Text: mark}},
		rs...)
}
