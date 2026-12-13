// Underline is s painted as Paint paints it, and underlined: an address,
// as nroff marks one on a terminal.
func Underline(s, fg, bg string, bold bool) string {
	return paint(s, fg, bg, bold, true)
}
