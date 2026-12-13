func isRow(l line) bool {
	_, said, _ := row(l)
	return said != ""
}
