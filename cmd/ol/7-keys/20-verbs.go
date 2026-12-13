// verbs is what the lens can be asked, for -v (outline.Verbs).
func (l *lensing) verbs() [][3]string {
	var rows [][3]string
	for _, b := range l.bindings() {
		rows = append(rows, [3]string{b.key, b.verb, b.desc})
	}
	return rows
}
