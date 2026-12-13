// printable is s as a terminal shows it and nothing more: a tab as a space,
// and any other control character, which would move the cursor or change the
// colours, as ?.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return '?'
		}
		return r
	}, s)
}
