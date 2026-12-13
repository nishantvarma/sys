func (g cells) lines() []string {
	out := make([]string, len(g))
	for i, row := range g {
		out[i] = strings.TrimRight(string(row), " ")
	}
	return out
}
