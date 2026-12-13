// shown is rune r as a terminal shows it from visual column v, and the columns
// it takes: a tab runs to its stop, a wide rune takes two, and one that joins
// the rune before it, an accent, none. A control rune would move the cursor or
// change the colours, so it shows as ?, as in every view.
func shown(r rune, v int) (string, int) {
	switch {
	case r == '\t':
		n := tabWidth - v%tabWidth
		return strings.Repeat(" ", n), n
	case unicode.IsControl(r):
		return "?", 1
	}
	return string(r), tty.Width(string(r))
}
