// phrase is a cell's words, a space apart (words).
func phrase(c *tree.Node, bold bool) *ink {
	k := &ink{}
	for i, word := range words(c, look.Fore, bold) {
		if i > 0 {
			k.put(Run{Text: " "})
		}
		k.put(word.runs...)
	}
	return k
}
