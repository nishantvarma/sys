// verbs is what fm can be asked, for -v (outline.Verbs).
func verbs() [][3]string {
	var rows [][3]string
	for _, b := range bindings() {
		rows = append(rows, [3]string{b.key, b.verb, b.desc})
	}
	return rows
}
