// row is words as they stand in a row, each at its letter.
func row(words []desk.Word) (out string) {
	for _, w := range words {
		out += strings.Repeat(" ", w.X-tty.Width(out)) + w.Text
	}
	return out
}
