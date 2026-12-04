// textOf is rows as text, a row a line, the blanks at a line's end and the
// blank lines at the last's let go: what studio read prints of a slot,
// as tmux captures a pane's
func textOf(rows []*strip) string {
	var lines []string
	for _, k := range rows {
		var b strings.Builder
		for _, r := range k.runs {
			b.WriteString(r.text)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}
