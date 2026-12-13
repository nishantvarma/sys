func tabled(ls []line) bool {
	return len(ls) > 1 && strings.HasPrefix(ls[0].text, "|") &&
		dashed(ls[1].text)
}
