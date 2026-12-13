func paint(s, fg, bg string, bold, under bool) string {
	var b strings.Builder
	b.WriteString("\x1b[0")
	if bold {
		b.WriteString(";1")
	}
	if under {
		b.WriteString(";4")
	}
	if fg != "" {
		b.WriteString(";38;2;" + rgb(fg))
	}
	if bg != "" {
		b.WriteString(";48;2;" + rgb(bg))
	}
	b.WriteString("m" + s + Sgr0)
	return b.String()
}
