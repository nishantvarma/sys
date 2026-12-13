// String is the line as the terminal is sent it; "" colours are the palette's
// foreground and ground.
func (k *ink) String() string {
	var b strings.Builder
	for _, r := range k.runs {
		fg, bg := r.Color, r.Ground
		if fg == "" {
			fg = palette.Fore
		}
		if bg == "" {
			bg = palette.Ground
		}
		if r.Under {
			b.WriteString(tty.Underline(r.Text, fg, bg, r.Bold))
			continue
		}
		b.WriteString(tty.Paint(r.Text, fg, bg, r.Bold))
	}
	return b.String()
}
