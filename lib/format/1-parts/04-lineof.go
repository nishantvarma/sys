func lineOf(n int, text string) line {
	t := outline.Untab(strings.TrimRight(text, " "+CR))
	body := strings.TrimLeft(t, " ")
	return line{n, len(t) - len(body), body}
}
