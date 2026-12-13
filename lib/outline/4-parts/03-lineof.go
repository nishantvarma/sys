func lineOf(n int, text string) line {
	t := untab(strings.TrimRight(text, " \r"))
	body := strings.TrimLeft(t, " ")
	return line{n, len(t) - len(body), body}
}
