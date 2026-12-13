// hung runs text on with the first lines under it that stand at column col
// and have no mark of their own, as outline.Text hangs them. It returns the
// text and the lines left under it.
func hung(text string, under []line, col int) (string, []line) {
	for len(under) > 0 && under[0].in == col && under[0].text != "" &&
		outline.Mark(under[0].text) == 0 {
		text += " " + under[0].text
		under = under[1:]
	}
	return text, under
}
