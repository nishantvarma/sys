// textOf is rows as text, with no blanks at the end of a line and no blank
// lines at the end, as tmux captures a pane: what fr read prints of a view.
func textOf(rows []*strip) string {
	var lines []string
	for _, k := range rows {
		var b strings.Builder
		for _, r := range k.runs {
			b.WriteString(r.text)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return strings.TrimRight(strings.Join(lines, NL), NL)
}
