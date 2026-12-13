func caret(open, opens bool) string {
	switch {
	case open:
		return "▾ "
	case opens:
		return "▸ "
	}
	return "  "
}
