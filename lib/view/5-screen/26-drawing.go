// drawing is a line of a picture in its looks: borders and a message's line
// faint, a message's head in the accent; a note's why, all faint.
func drawing(s string, why bool) *ink {
	k := &ink{}
	for _, c := range s {
		fg := palette.Fore
		switch {
		case why, strings.ContainsRune("─│╭╮╰╯┬┴├┤┼┌┐└┘", c):
			fg = palette.Faint
		case strings.ContainsRune("▼▲▶◀", c):
			fg = palette.Accent
		}
		if n := len(k.runs); n > 0 && k.runs[n-1].Color == fg {
			k.runs[n-1].Text += string(c)
			k.w += tty.Width(string(c))
			continue
		}
		k.add(string(c), fg, "", false)
	}
	return k
}
