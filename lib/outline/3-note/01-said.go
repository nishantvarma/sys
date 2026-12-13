func said(items []*Node) string {
	var words []string
	for _, n := range items {
		words = append(words, n.Text)
		if len(n.Kids) > 0 {
			words = append(words, said(n.Kids))
		}
	}
	return strings.Join(words, " ")
}
