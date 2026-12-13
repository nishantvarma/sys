func modeColour(name string) string {
	switch name {
	case "insert":
		return palette.Plus
	case "extend":
		return palette.Link
	}
	return palette.Accent
}
