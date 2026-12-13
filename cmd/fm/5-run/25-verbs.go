// verbs is what fm can be asked, for -v (outline.Verbs).
func verbs() [][3]string {
	m := &fm{}
	m.bind()
	var rows [][3]string
	for _, b := range m.order {
		rows = append(rows, [3]string{b.key, b.verb, b.desc})
	}
	return rows
}
