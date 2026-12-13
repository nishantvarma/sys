func rgb(c vt.Color) [3]uint8 {
	switch {
	case c == vt.Fore:
		return fore
	case c == vt.Back:
		return back
	case c < 16:
		return ansi[c]
	}
	r, g, b, _ := c.Rgb()
	return [3]uint8{r, g, b}
}
