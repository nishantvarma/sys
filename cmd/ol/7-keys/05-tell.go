// tell prints what the lens can be asked, for -v (outline.Verbs).
func (l *lensing) tell() error {
	var rows [][3]string
	for _, b := range l.bindings() {
		rows = append(rows, [3]string{b.key, b.verb, b.desc})
	}
	outline.Verbs(os.Stdout, rows)
	return nil
}
