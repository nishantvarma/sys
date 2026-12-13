// Paint is s drawn in colour fg on ground bg, each from the palette, or
// "" for the terminal's own, and bold when asked; the look ends with s.
func Paint(s, fg, bg string, bold bool) string {
	return paint(s, fg, bg, bold, false)
}
