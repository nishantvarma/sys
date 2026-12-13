// verbs is what ed can be asked, for -v (outline.Verbs), each with what its
// key's help says.
func verbs() [][3]string {
	says := map[string]string{}
	for _, b := range normalKeys() {
		says[b.key] = b.desc
	}
	var rows [][3]string
	for _, s := range sayings() {
		rows = append(rows, [3]string{s.key, s.verb, says[s.key]})
	}
	return rows
}
