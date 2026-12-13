// phrase is a cell's words, a space apart (words).
func phrase(c *outline.Node, bold bool) *ink {
	k := &ink{}
	for i, word := range words(c, palette.Fore, bold) {
		if i > 0 {
			k.put(Run{Text: " "})
		}
		k.put(word.runs...)
	}
	return k
}
