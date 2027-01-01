func modeColour(name string) string {
	switch name {
	case "insert":
		return look.Plus
	case "extend":
		return look.Link
	}
	return look.Accent
}
