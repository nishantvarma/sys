func first(ls []line) string {
	for _, l := range ls {
		if l.text != "" {
			return l.text
		}
	}
	return ""
}
