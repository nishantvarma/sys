// defcolor is the colour SGR 38 or 48 at args[*i] names, st's tdefcolor:
// after 2 its red, green and blue, after 5 its index. *i moves past what
// it read; ok is false when they name none.
func defcolor(args []int, i *int) (c Color, ok bool) {
	if *i+1 >= len(args) {
		return 0, false
	}
	switch args[*i+1] {
	case 2:
		if *i+4 >= len(args) {
			return 0, false
		}
		r, g, b := args[*i+2], args[*i+3], args[*i+4]
		*i += 4
		if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
			return 0, false
		}
		return truecolor | Color(r)<<16 | Color(g)<<8 | Color(b), true
	case 5:
		if *i+2 >= len(args) {
			return 0, false
		}
		*i += 2
		if args[*i] < 0 || args[*i] > 255 {
			return 0, false
		}
		return Color(args[*i]), true
	}
	return 0, false
}
