// textOf is rows as text, without the blanks at the end of each line or the
// blank lines at the end. It is what studio read prints of a slot, as tmux
// captures a pane.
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
