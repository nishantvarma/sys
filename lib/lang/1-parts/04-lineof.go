func lineOf(n int, text string) line {
	t := tree.Untab(strings.TrimRight(text, " "+CR))
	body := strings.TrimLeft(t, " ")
	return line{n, len(t) - len(body), body}
}
