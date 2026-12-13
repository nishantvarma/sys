// Shown is rune r of a text as a view shows it from column col, and the
// columns it takes: a tab runs to its stop, four apart, a wide rune takes two,
// and one that joins the rune before it, an accent, none. A control rune would
// move the cursor or change the colours, so it shows as ?.
func Shown(r rune, col int) (string, int) {
	switch {
	case r == '\t':
		n := 4 - col%4
		return strings.Repeat(" ", n), n
	case unicode.IsControl(r):
		return "?", 1
	}
	return string(r), Width(string(r))
}
