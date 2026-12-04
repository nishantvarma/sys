// modeColour is the colour the status says a mode in, from the palette:
// insert as an addition is, extend as a link is, normal in the accent.
func modeColour(name string) string {
	switch name {
	case "insert":
		return palette.Plus
	case "extend":
		return palette.Link
	}
	return palette.Accent
}
