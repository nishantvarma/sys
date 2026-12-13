// cells cuts a table's line at each | and trims the padding. A | after a
// backslash, \|, is a letter of its cell.
func cells(text string) []string {
	var out []string
	var c strings.Builder
	for i := 0; i < len(text); i++ {
		switch {
		case strings.HasPrefix(text[i:], `\|`):
			c.WriteByte('|')
			i++
		case text[i] == '|':
			out = append(out, strings.TrimSpace(c.String()))
			c.Reset()
		default:
			c.WriteByte(text[i])
		}
	}
	if last := strings.TrimSpace(c.String()); last != "" {
		out = append(out, last)
	}
	return out[1:] // the line starts with |: nothing before it
}
